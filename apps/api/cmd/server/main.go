package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/vibekotha/api/internal/config"
	"github.com/vibekotha/api/internal/db"
	"github.com/vibekotha/api/internal/server"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config", "err", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGTERM, syscall.SIGINT)
	defer stop()

	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		slog.Warn("database not reachable at startup; /readyz will return 503", "err", err)
	} else {
		defer pool.Close()
		if pingErr := pool.Ping(ctx); pingErr != nil {
			slog.Warn("database ping failed at startup; /readyz will return 503", "err", pingErr)
		} else {
			slog.Info("database connection established")
		}
	}

	slog.Info("vibekotha api listening", "port", cfg.Port)
	if serveErr := server.New(cfg, pool).ListenAndServe(ctx); serveErr != nil {
		slog.Error("server stopped", "err", serveErr)
		os.Exit(1)
	}
}
