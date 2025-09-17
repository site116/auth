package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"auth/internal/config"
	"auth/internal/database"
	authservice "auth/internal/service/auth"
	"auth/internal/storage"
	transporthttp "auth/internal/transport/http"
)

func main() {
	logger := log.New(os.Stdout, "", log.LstdFlags|log.LUTC|log.Lshortfile)

	cfg := config.Load()

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := database.RunMigrations(ctx, cfg.DatabaseURL); err != nil {
		logger.Fatalf("failed to run migrations: %v", err)
	}

	repo := storage.NewPostgresUserRepository(cfg.DatabaseURL)
	svc := authservice.NewService(repo)
	endpoints := transporthttp.MakeEndpoints(svc)
	handler := transporthttp.NewHTTPHandler(endpoints, logger)

	srv := &http.Server{
		Addr:    cfg.HTTPAddr,
		Handler: handler,
	}

	go func() {
		logger.Printf("HTTP server listening on %s", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Printf("HTTP server error: %v", err)
		}
	}()

	sigCtx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	<-sigCtx.Done()

	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		logger.Printf("graceful shutdown failed: %v", err)
	} else {
		logger.Println("server shutdown complete")
	}
}
