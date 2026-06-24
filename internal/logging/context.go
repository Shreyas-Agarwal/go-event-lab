package logging

import (
	"context"
	"log/slog"
)

// Unique zero-allocation private type to ensure absolute context safety
type loggerKeyType struct{}

var loggerKey loggerKeyType

// WithLogger embeds a specific logger into the context
func WithLogger(ctx context.Context, logger *slog.Logger) context.Context {
	return context.WithValue(ctx, loggerKey, logger)
}

// FromContext retrieves the logger from context, falling back to standard default.
func FromContext(ctx context.Context) *slog.Logger {
	if logger, ok := ctx.Value(loggerKey).(*slog.Logger); ok {
		return logger
	}
	return slog.Default()
}