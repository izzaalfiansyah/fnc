package log

import (
	"log/slog"
	"os"

	"lentera/core"
)

var Logger *slog.Logger

func LoadLogger() {
	handler := slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{
		Level: core.Env.Log.Level,
	})
	Logger = slog.New(handler)
	slog.SetDefault(Logger)
}
