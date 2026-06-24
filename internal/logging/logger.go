package logging

import (
	"log/slog"
	"os"
)

// Config holds settings for the logger.
type Config struct {
	Level     slog.Level
	AddSource bool
	Format    string // "json" or "text"
}

// New returns a new slog.Logger based on the provided configuration.
func New(cfg Config) *slog.Logger {
	var handler slog.Handler
	opts := &slog.HandlerOptions{
		Level:     cfg.Level,
		AddSource: cfg.AddSource,
	}

	if cfg.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	} else {
		handler = slog.NewTextHandler(os.Stdout, opts)
	}

	return slog.New(handler)
}

// NewDevelopment returns a human-readable text logger for local console output at debug level.
func NewDevelopment() *slog.Logger {
	return slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelDebug,
	}))
}

// WithFields provides a helper to extend logger instances with attributes.
func WithFields(logger *slog.Logger, args ...any) *slog.Logger {
	return logger.With(args...)
}