package validation

import (
	"context"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/experiments/backpressure"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
)

func TestBackpressureValidation(t *testing.T) {
	exp := backpressure.NewExperiment()

	// Setup parameters:
	// Consumer Capacity = 20,000 events/sec
	// Producer Rate = 50,000 events/sec (strictly greater than consumer capacity)
	// Queue Capacity = 50
	cfg := experiment.Config{
		Name:          "backpressure-validation",
		Duration:      100 * time.Millisecond,
		Warmup:        50 * time.Millisecond,
		Iterations:    1,
		ProducerRate:  50000,
		WorkerCount:   2,
		QueueCapacity: 50,
		PayloadSize:   64,
	}

	res, err := exp.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("backpressure experiment failed: %v", err)
	}

	t.Logf("Measured throughput: %.2f ops/sec | PeakQueueDepth: %d | TimeToCollapse: %s",
		res.Throughput, res.PeakQueueDepth, res.TimeToCollapse)

	// Assertions to validate overload condition
	if res.PeakQueueDepth != cfg.QueueCapacity {
		t.Errorf("expected queue depth to hit max capacity (%d), got %d", cfg.QueueCapacity, res.PeakQueueDepth)
	}

	if res.TimeToCollapse <= 0 {
		t.Errorf("expected positive time to collapse, got %s", res.TimeToCollapse)
	}
}
