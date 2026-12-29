package logger

import (
	"log/slog"
	"os"
	"strings"

	"github.com/sapiderman/seed-go/internal/config"
)

// level is shared by the JSON handler so ConfigureLogging applies to all loggers.
var level = new(slog.LevelVar)

// Setup installs the JSON logger used by the service.
func Setup() {
	level.Set(slog.LevelDebug)
	slog.SetDefault(slog.New(slog.NewJSONHandler(os.Stdout, &slog.HandlerOptions{Level: level})))
}

// ConfigureLogging set logging lever from config
func ConfigureLogging() {
	lLevel := config.C.Server.LogLevel

	lvl := slog.LevelError
	switch strings.ToUpper(lLevel) {
	case "TRACE":
		lvl = slog.LevelDebug - 4
	case "DEBUG":
		lvl = slog.LevelDebug
	case "INFO":
		lvl = slog.LevelInfo
	case "WARN":
		lvl = slog.LevelWarn
	case "ERROR", "FATAL":
		lvl = slog.LevelError
	default:
		slog.Warn("Unknown level, log level set to ERROR", "level", lLevel)
	}
	level.Set(lvl)

	slog.Info("Setting log level to", "level", lLevel)
}
