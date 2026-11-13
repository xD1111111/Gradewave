package logger

import (
	"log/slog"
	"os"

	"github.com/xD1111111/Gradewave/internal/config"
)

func New(environment config.Environment) *slog.Logger {
	level := slog.LevelInfo
	if environment.IsDev() {
		level = slog.LevelDebug
	}
	return slog.New(slog.NewJSONHandler(os.Stdout, new(slog.HandlerOptions{Level: level})))
}
