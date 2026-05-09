package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/joho/godotenv"

	"bullish-api/internal/bullish"
	"bullish-api/internal/config"
	"bullish-api/internal/httpapi"
)

func main() {
	_ = godotenv.Load() // loads .env if present; ignores error if missing
	cfg := config.Load()
	logger := log.New(os.Stdout, "bullish-api ", log.LstdFlags|log.LUTC)

	client := bullish.NewClient(cfg, logger)
	server := httpapi.NewServer(cfg, client, logger)

	httpServer := &http.Server{
		Addr:              cfg.ServerAddr,
		Handler:           server.Routes(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		logger.Printf("listening on %s", cfg.ServerAddr)
		if err := httpServer.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("server error: %v", err)
		}
	}()

	shutdownCh := make(chan os.Signal, 1)
	signal.Notify(shutdownCh, syscall.SIGINT, syscall.SIGTERM)
	<-shutdownCh

	ctx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()

	if err := httpServer.Shutdown(ctx); err != nil {
		logger.Printf("shutdown error: %v", err)
	}
}
