package validation

import (
	"context"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/experiments/workerpool"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/benchmark"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
)

// TestFrameworkMeasurementSanity validates that execution metrics (throughput, latency, memory, CPU)
// are captured correctly when running a standard worker pool pipeline.
func TestFrameworkMeasurementSanity(t *testing.T) {
	exec := benchmark.NewDefaultExecutor()
	exp := workerpool.NewExperiment()

	cfg := experiment.Config{
		Name:          "validation-sanity",
		Duration:      100 * time.Millisecond,
		Warmup:        50 * time.Millisecond,
		Iterations:    1,
		ProducerRate:  20000,
		WorkerCount:   4,
		QueueCapacity: 500,
		PayloadSize:   64,
	}

	res, err := exec.Execute(context.Background(), exp, cfg)
	if err != nil {
		t.Fatalf("failed to execute validation check: %v", err)
	}

	// 1. Throughput check: Should be close to target 20k/s
	if res.Throughput < 15000 || res.Throughput > 25000 {
		t.Errorf("throughput out of expected bounds: expected ~20000, got %.2f", res.Throughput)
	}

	// 2. Latency checks: All metrics should be positive and non-zero
	if res.AverageLatency <= 0 {
		t.Errorf("expected positive average latency, got %v", res.AverageLatency)
	}
	if res.P50Latency <= 0 || res.P95Latency <= 0 || res.P99Latency <= 0 {
		t.Errorf("expected positive latency percentiles, got P50=%v, P95=%v, P99=%v", res.P50Latency, res.P95Latency, res.P99Latency)
	}

	// 3. Peak memory check: Should be non-zero
	if res.PeakMemoryBytes == 0 {
		t.Errorf("expected non-zero peak memory tracking")
	}

	// 4. CPU utilization check: Should be valid percentage (>= 0)
	if res.CPUUtilization < 0.0 {
		t.Errorf("expected non-negative CPU utilization, got %.2f%%", res.CPUUtilization)
	}
}
