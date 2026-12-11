package main

import (
	"context"
	"database/sql"
	"log"
	"net"
	"os/signal"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"google.golang.org/grpc"
	"google.golang.org/grpc/health"
	healthpb "google.golang.org/grpc/health/grpc_health_v1"
	"google.golang.org/grpc/reflection"

	authv1 "auth/auth/v1"
	"auth/internal/config"
	"auth/internal/grpcserver"
	"auth/internal/repository/pg"
	"auth/internal/security"
	"auth/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	db, err := sql.Open("pgx", cfg.DatabaseURL)
	if err != nil {
		log.Fatalf("open database: %v", err)
	}
	defer db.Close()

	db.SetMaxOpenConns(10)
	db.SetMaxIdleConns(5)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	err = db.PingContext(pingCtx)
	cancel()
	if err != nil {
		log.Fatalf("ping database: %v", err)
	}
	log.Println("connected to PostgreSQL")

	tokens, err := security.NewJWTIssuer(cfg.JWTSecret, cfg.JWTTTL)
	if err != nil {
		log.Fatalf("jwt: %v", err)
	}

	svc := service.New(pg.NewUserRepository(db), security.NewBcryptHasher(), tokens)

	listener, err := net.Listen("tcp", net.JoinHostPort("0.0.0.0", cfg.GRPCPort))
	if err != nil {
		log.Fatalf("listen: %v", err)
	}

	server := grpc.NewServer()
	authv1.RegisterAuthServiceServer(server, grpcserver.New(svc))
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

	log.Printf("auth gRPC server listening on %s", listener.Addr())
	if err := server.Serve(listener); err != nil {
		log.Printf("serve: %v", err)
	}
}
