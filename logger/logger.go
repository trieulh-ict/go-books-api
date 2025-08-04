package logger

import (
	"log/slog"
	"os"

	"github.com/go-chi/httplog/v2"
)

func NewLogger(serviceName string) *httplog.Logger {
	logger := httplog.NewLogger(serviceName, httplog.Options{
		JSON: true,
	})
	logger.Logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	return logger
}