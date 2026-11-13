package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/xD1111111/Gradewave/internal/app"
	"github.com/xD1111111/Gradewave/internal/config"
	"github.com/xD1111111/Gradewave/internal/logger"
)

func main() { os.Exit(run()) }

func run() int {
	cfg, err := config.Load()
	if err != nil {
		logger.New(config.EnvDev).Error("error loading config", "error", err)
		return 1
	}
	log := logger.New(cfg.Environment)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	a, err := app.NewApp(ctx, cfg, log)
	if err != nil {
		log.Error("error creating app", slog.Any("error", err))
		return 1
	}
	defer a.Close()

	if err := a.Start(ctx, cfg); err != nil {
		log.Error("failed to start app", slog.Any("error", err))
		return 1
	}
	return 0
}
