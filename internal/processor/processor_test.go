package processor

import (
	"context"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

func TestNoOpProcessor(t *testing.T) {
	proc := NewNoOpProcessor()
	err := proc.Process(context.Background(), event.Event{})
	if err != nil {
		t.Errorf("expected no error from NoOpProcessor, got %v", err)
	}
}

func TestDelayProcessor(t *testing.T) {
	proc := NewDelayProcessor(10 * time.Millisecond)
	start := time.Now()
	err := proc.Process(context.Background(), event.Event{})
	if err != nil {
		t.Errorf("expected no error from DelayProcessor, got %v", err)
	}
	elapsed := time.Since(start)
	if elapsed < 10*time.Millisecond {
		t.Errorf("expected delay of at least 10ms, got %s", elapsed)
	}
}
