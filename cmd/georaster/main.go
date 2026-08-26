package main

import (
	"context"
	"errors"
	"example.com/georaster/internal/application"
	"example.com/georaster/internal/config"
	"example.com/georaster/internal/memory"
	"example.com/georaster/internal/objectstore"
	"example.com/georaster/internal/observability"
	transport "example.com/georaster/internal/transport/http"
	"example.com/georaster/internal/worker"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
)

func main() {
	cfg := config.Load()
	if err := cfg.Validate(); err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(2)
	}
	logger := observability.Logger()
	store := memory.NewStore()
	objects := objectstore.New()
	svc := application.New(memory.DatasetRepo{S: store}, memory.JobRepo{S: store}, memory.ArtifactRepo{S: store}, objects)
	pool := worker.New(svc, cfg.Workers, logger)
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()
	pool.Start(ctx)
	srv := &http.Server{Addr: cfg.HTTPAddr, Handler: transport.New(svc, logger, cfg.MaxBodyBytes).Handler()}
	go func() {
		logger.Info("server listening", "addr", cfg.HTTPAddr)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("server failed", "error", err)
			stop()
		}
	}()
	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.ShutdownTimeout)
	defer cancel()
	_ = srv.Shutdown(shutdownCtx)
	pool.Stop()
	logger.Info("server stopped")
}
