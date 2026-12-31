package main

import (
	"log/slog"
	"os"

	"github.com/vibekotha/api/internal/config"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("config error", "err", err)
		os.Exit(1)
	}
	_ = cfg
	slog.Info("vibekotha api starting")
}
