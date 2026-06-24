package batching

import (
	"context"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

func TestBatchAggregator_FullBatchesAndFlush(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	input := make(chan event.Event, 300)
	output := make(chan []event.Event, 10)

	// Start aggregator: BatchSize = 100, Timeout = 10s (disabled practically for fill checks)
	go RunBatchAggregator(ctx, input, output, 100, 10*time.Second)

	// Send 250 items
	for i := 0; i < 250; i++ {
		input <- event.Event{ID: "ev"}
	}
	close(input)

	// Expecting:
	// Batch 1: size 100
	// Batch 2: size 100
	// Batch 3: size 50 (flushed due to close)
	var batchSizes []int
	for b := range output {
		batchSizes = append(batchSizes, len(b))
	}

	if len(batchSizes) != 3 {
		t.Fatalf("expected 3 batches, got %d", len(batchSizes))
	}

	if batchSizes[0] != 100 || batchSizes[1] != 100 || batchSizes[2] != 50 {
		t.Errorf("expected batch sizes [100, 100, 50], got %v", batchSizes)
	}
}

func TestBatchAggregator_TimeoutFlush(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	input := make(chan event.Event, 10)
	output := make(chan []event.Event, 10)

	// Start aggregator: BatchSize = 10, Timeout = 10ms
	go RunBatchAggregator(ctx, input, output, 10, 10*time.Millisecond)

	// Send 5 items (less than BatchSize of 10)
	for i := 0; i < 5; i++ {
		input <- event.Event{ID: "ev"}
	}

	// Wait for the timeout to trigger the flush (10ms timeout, let's wait 30ms)
	select {
	case batch, ok := <-output:
		if !ok {
			t.Fatalf("output channel closed prematurely")
		}
		if len(batch) != 5 {
			t.Errorf("expected flushed batch size 5, got %d", len(batch))
		}
	case <-time.After(100 * time.Millisecond):
		t.Errorf("expected batch to flush via timeout, but timed out waiting for output")
	}
}
