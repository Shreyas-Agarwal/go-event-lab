package queuecapacity

import (
	"context"
	"runtime"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/queue"
)

func TestQueueCapacityExperiment(t *testing.T) {
	exp := NewExperiment()
	if exp.Name() != "queue-capacity" {
		t.Errorf("expected name queue-capacity, got %s", exp.Name())
	}

	cfg := experiment.Config{
		Name:          "queue-capacity-test",
		Duration:      100 * time.Millisecond,
		Warmup:        50 * time.Millisecond,
		Iterations:    1,
		ProducerRate:  1000,
		WorkerCount:   2,
		QueueCapacity: 10,
		PayloadSize:   64,
	}

	res, err := exp.Run(context.Background(), cfg)
	if err != nil {
		t.Fatalf("experiment failed: %v", err)
	}

	if res.Throughput <= 0 {
		t.Errorf("expected positive throughput, got %f", res.Throughput)
	}
}

func TestQueueCapacityMemoryImpact(t *testing.T) {
	// Baseline GC
	runtime.GC()
	var startMem runtime.MemStats
	runtime.ReadMemStats(&startMem)

	ctx := context.Background()
	payloadSize := 1024

	// 1. Saturated queue with capacity = 100
	qSmall := queue.NewChannelQueue(100)
	for i := 0; i < 100; i++ {
		_ = qSmall.Enqueue(ctx, event.Event{Payload: make([]byte, payloadSize)})
	}
	runtime.GC()
	var smallMem runtime.MemStats
	runtime.ReadMemStats(&smallMem)

	// Clean up small queue
	qSmall.Close()

	// 2. Saturated queue with capacity = 100000
	qLarge := queue.NewChannelQueue(100000)
	for i := 0; i < 100000; i++ {
		_ = qLarge.Enqueue(ctx, event.Event{Payload: make([]byte, payloadSize)})
	}
	runtime.GC()
	var largeMem runtime.MemStats
	runtime.ReadMemStats(&largeMem)

	// Clean up large queue
	qLarge.Close()

	t.Logf("Small Queue (100) HeapAlloc: %d bytes | Large Queue (100000) HeapAlloc: %d bytes", smallMem.HeapAlloc, largeMem.HeapAlloc)

	// HeapAlloc for large queue must be significantly higher due to preallocated events and payloads
	if largeMem.HeapAlloc <= smallMem.HeapAlloc {
		t.Errorf("expected large queue heap size to exceed small queue heap size")
	}
}
