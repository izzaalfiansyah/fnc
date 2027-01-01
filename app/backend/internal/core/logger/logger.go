package logger

import (
	"log/slog"
	"os"

	"fnc/internal/core/config"
)

var Logger *slog.Logger

type LoggerFunc func(msg string, args ...any)

var (
	Info  LoggerFunc
	Debug LoggerFunc
	Error LoggerFunc
	Warn  LoggerFunc
)

func LoadLogger() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: config.Log.Level,
	})
	Logger = slog.New(handler)
	slog.SetDefault(Logger)

	Info = Logger.Info
	Debug = Logger.Debug
	Error = Logger.Error
	Warn = Logger.Warn
}
