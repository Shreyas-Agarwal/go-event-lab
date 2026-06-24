package generator

import (
	"context"
	"testing"
)

func TestSyntheticGenerator(t *testing.T) {
	gen := NewSyntheticGenerator(1000, 10)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	ev, err := gen.Generate(ctx)
	if err != nil {
		t.Fatalf("failed to generate event: %v", err)
	}

	if ev.Type != "synthetic" {
		t.Errorf("expected type synthetic, got %s", ev.Type)
	}
	if len(ev.Payload) != 10 {
		t.Errorf("expected payload size 10, got %d", len(ev.Payload))
	}

	// Test cancellation
	cancel()
	_, err = gen.Generate(ctx)
	if err == nil {
		t.Errorf("expected error on cancelled context, got nil")
	}
}

func TestStaticGenerator(t *testing.T) {
	gen := NewStaticGenerator()
	ctx := context.Background()

	ev, err := gen.Generate(ctx)
	if err != nil {
		t.Fatalf("failed to generate static event: %v", err)
	}

	if ev.Type != "static" {
		t.Errorf("expected type static, got %s", ev.Type)
	}
	if ev.ID != "" {
		t.Errorf("expected empty ID, got %s", ev.ID)
	}
	if !ev.Timestamp.IsZero() {
		t.Errorf("expected zero timestamp, got %v", ev.Timestamp)
	}
	if len(ev.Payload) != 1024 {
		t.Errorf("expected payload size 1024, got %d", len(ev.Payload))
	}
}

func TestSyntheticGenerator_DisableTimestamps(t *testing.T) {
	gen := NewSyntheticGenerator(1000, 10).WithDisableTimestamps(true)
	ctx := context.Background()

	ev, err := gen.Generate(ctx)
	if err != nil {
		t.Fatalf("failed to generate synthetic event: %v", err)
	}

	if !ev.Timestamp.IsZero() {
		t.Errorf("expected zero timestamp when disabled, got %v", ev.Timestamp)
	}
}
