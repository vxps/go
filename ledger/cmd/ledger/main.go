package main

import (
	"context"
	"log"
	"net"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	"ledger/internal/app"
	"ledger/internal/config"
	"ledger/internal/grpcserver"
	ledgerv1 "ledger/ledger/v1"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	startCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	svc, closeApp, err := app.New(startCtx, cfg)
	cancel()
	if err != nil {
		log.Fatalf("init ledger: %v", err)
	}
	defer func() {
		if err := closeApp(); err != nil {
			log.Printf("close resources: %v", err)
		}
	}()

	listener, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	server := grpc.NewServer()
	ledgerv1.RegisterLedgerServiceServer(server, grpcserver.New(svc))
	healthpb.RegisterHealthServer(server, health.NewServer())
	reflection.Register(server)

	go func() {
		<-ctx.Done()
		log.Println("shutting down gRPC server")

		stopped := make(chan struct{})
		go func() {
			server.GracefulStop()
			close(stopped)
		}()

		select {
		case <-stopped:
		case <-time.After(cfg.ShutdownTimeout):
			server.Stop()
		}
	}()

	log.Printf("ledger gRPC server listening on %s", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Printf("serve: %v", err)
	}
}
