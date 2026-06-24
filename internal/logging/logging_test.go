package logging

import (
	"context"
	"log/slog"
	"testing"
)

func TestLoggerCreationAndContext(t *testing.T) {
	cfg := Config{
		Level:  slog.LevelDebug,
		Format: "text",
	}
	logger := New(cfg)
	if logger == nil {
		t.Fatalf("expected logger, got nil")
	}

	devLogger := NewDevelopment()
	if devLogger == nil {
		t.Fatalf("expected development logger, got nil")
	}

	// Context embedding
	ctx := WithLogger(context.Background(), logger)
	retrieved := FromContext(ctx)
	if retrieved != logger {
		t.Errorf("retrieved logger does not match embedded logger")
	}

	// Fallback
	retrievedDefault := FromContext(context.Background())
	if retrievedDefault == nil {
		t.Errorf("expected fallback default logger, got nil")
	}

	// Experiment Logger
	attrs := ExperimentAttrs{
		Name: "test-attrs",
	}
	expLogger := ExperimentLogger(logger, attrs)
	if expLogger == nil {
		t.Errorf("expected experiment logger, got nil")
	}
}
