package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os/signal"
	"syscall"
	"time"

	"google.golang.org/grpc"
	"google.golang.org/grpc/credentials/insecure"

	"gateway/internal/api"
	"gateway/internal/authclient"
	"gateway/internal/config"
	"gateway/internal/jwtauth"
	"gateway/internal/ledgerclient"
	"gateway/internal/readiness"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	ledgerConn, err := grpc.NewClient(cfg.LedgerAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("ledger client: %v", err)
	}
	defer ledgerConn.Close()

	authConn, err := grpc.NewClient(cfg.AuthAddr, grpc.WithTransportCredentials(insecure.NewCredentials()))
	if err != nil {
		log.Fatalf("auth client: %v", err)
	}
	defer authConn.Close()

	log.Printf("ledger at %s, auth at %s", cfg.LedgerAddr, cfg.AuthAddr)

	verifier, err := jwtauth.NewVerifier(cfg.JWTSecret)
	if err != nil {
		log.Fatalf("jwt: %v", err)
	}

	handler := api.NewHandler(
		ledgerclient.New(ledgerConn),
		authclient.New(authConn),
		readiness.New(map[string]grpc.ClientConnInterface{
			"ledger": ledgerConn,
			"auth":   authConn,
		}),
	)

	server := &http.Server{
		Addr:              ":" + cfg.HTTPPort,
		Handler:           api.NewRouter(handler, verifier, cfg.RequestTimeout),
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("gateway listening on %s, request timeout %s", server.Addr, cfg.RequestTimeout)
		if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("http server: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("shutting down gateway")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()

	if err := server.Shutdown(shutdownCtx); err != nil {
		log.Printf("shutdown: %v", err)
	}
}
