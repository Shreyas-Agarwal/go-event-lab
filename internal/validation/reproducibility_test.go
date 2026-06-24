package validation

import (
	"context"
	"math"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/experiments/workerpool"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
)

func TestExperimentReproducibility(t *testing.T) {
	exp := workerpool.NewExperiment()
	cfg := experiment.Config{
		Name:          "reproducibility-test",
		Duration:      100 * time.Millisecond,
		Warmup:        50 * time.Millisecond,
		Iterations:    1,
		ProducerRate:  50000,
		WorkerCount:   4,
		QueueCapacity: 1000,
		PayloadSize:   64,
	}

	const runs = 5
	var throughputs []float64
	var latencies []float64
	var memories []float64

	for i := 0; i < runs; i++ {
		res, err := exp.Run(context.Background(), cfg)
		if err != nil {
			t.Fatalf("run %d failed: %v", i, err)
		}
		throughputs = append(throughputs, res.Throughput)
		latencies = append(latencies, float64(res.AverageLatency.Nanoseconds())/1e6)
		memories = append(memories, float64(res.PeakMemoryBytes)/(1024*1024))
	}

	tpMean, tpStd := stats(throughputs)
	latMean, latStd := stats(latencies)
	memMean, memStd := stats(memories)

	t.Logf("Throughput Mean: %.2f ops/sec | StdDev: %.4f | CV: %.2f%%", tpMean, tpStd, safeCV(tpMean, tpStd))
	t.Logf("Latency Mean: %.4f ms | StdDev: %.4f | CV: %.2f%%", latMean, latStd, safeCV(latMean, latStd))
	t.Logf("Memory Mean: %.4f MB | StdDev: %.4f | CV: %.2f%%", memMean, memStd, safeCV(memMean, memStd))
}

func stats(data []float64) (mean, stdDev float64) {
	n := float64(len(data))
	if n == 0 {
		return 0, 0
	}
	var sum float64
	for _, val := range data {
		sum += val
	}
	mean = sum / n

	if len(data) <= 1 {
		return mean, 0
	}

	var sumSqDiff float64
	for _, val := range data {
		diff := val - mean
		sumSqDiff += diff * diff
	}
	variance := sumSqDiff / (n - 1)
	stdDev = math.Sqrt(variance)
	return
}

func safeCV(mean, stdDev float64) float64 {
	if mean <= 0 {
		return 0
	}
	return (stdDev / mean) * 100
}
