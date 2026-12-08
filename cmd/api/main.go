package main

import (
	"context"
	"fmt"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/chukwiz/stockroom/internal/config"
	"github.com/chukwiz/stockroom/internal/repository"
	"github.com/chukwiz/stockroom/internal/server"
)

func main() {
	logger := slog.New(slog.NewJSONHandler(os.Stdout, nil))

	if err := run(logger); err != nil {
		logger.Error("server exited", "err", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	pool, err := repository.NewPool(ctx, cfg.DB)
	if err != nil {
		return fmt.Errorf("create pool: %w", err)
	}
	defer pool.Close()
	logger.Info("database connected")

	srv := server.New(cfg.HTTP, cfg.Env, logger,
		server.Check{Name: "postgres", Ping: pool.Ping},
	)
	srvError := make(chan error, 1)

	go func() {
		logger.Info("server starting", "addr", cfg.HTTP.Addr)
		srvError <- srv.Start()
	}()

	select {
	case err := <-srvError:
		return fmt.Errorf("server failed: %w", err)

	case <-ctx.Done():
		logger.Info("shutdown signal received")
		stop()

		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.HTTP.ShutdownTimeout)
		defer cancel()

		if err := srv.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("server shutdown: %w", err)
		}

		logger.Info("server stopped")
		return <-srvError
	}
}
