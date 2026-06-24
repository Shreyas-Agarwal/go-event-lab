package batching

import (
	"context"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
)

func TestBatchingExperiment(t *testing.T) {
	exp := NewExperiment()
	if exp.Name() != "batching" {
		t.Errorf("expected name batching, got %s", exp.Name())
	}

	cfg := experiment.Config{
		Name:               "batching-test",
		Duration:           100 * time.Millisecond,
		Warmup:             50 * time.Millisecond,
		Iterations:         1,
		ProducerRate:       1000,
		WorkerCount:        2,
		QueueCapacity:      10,
		PayloadSize:        64,
		BatchSize:          2,
		BatchFlushInterval: 10 * time.Millisecond,
	}

	res, err := exp.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("experiment failed: %v", err)
	}

	if res.Throughput <= 0 {
		t.Errorf("expected positive throughput, got %f", res.Throughput)
	}
}
