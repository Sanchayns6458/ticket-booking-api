package logger

import (
	"log/slog"
	"os"

	"github.com/Sanchayns6458/ticket-booking-api/internal/config"
)

func LoadLogger(cfg config.Config) *slog.Logger {
	var loggerLevel slog.Level = slog.LevelDebug

	if cfg.Env == "production" {
		loggerLevel = slog.LevelInfo
	}

	hdl := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		AddSource: true,
		Level:     loggerLevel,
	})

	logger := slog.New(hdl)

	slog.SetDefault(logger)

	return logger
}
