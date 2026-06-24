package benchmark

import (
	"context"
	"fmt"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/persistence"
)

// Runner defines the high-level experiment suite runner.
type Runner interface {
	Run(
		ctx context.Context,
		exp experiment.Experiment,
		cfg experiment.Config,
	) (experiment.Result, error)
}

// DefaultRunner executes an experiment across multiple iterations, averages results, and saves the final run.
type DefaultRunner struct {
	executor Executor
	store    persistence.ResultStore
}

// NewDefaultRunner constructs a DefaultRunner.
func NewDefaultRunner(executor Executor, store persistence.ResultStore) *DefaultRunner {
	return &DefaultRunner{
		executor: executor,
		store:    store,
	}
}

// Run executes the given config multiple times, aggregates statistics, and records to store.
func (r *DefaultRunner) Run(
	ctx context.Context,
	exp experiment.Experiment,
	cfg experiment.Config,
) (experiment.Result, error) {
	iterations := cfg.Iterations
	if iterations <= 0 {
		iterations = 1
	}

	var results []experiment.Result
	for i := 0; i < iterations; i++ {
		res, err := r.executor.Execute(ctx, exp, cfg)
		if err != nil {
			return experiment.Result{}, fmt.Errorf("iteration %d failed: %w", i+1, err)
		}
		results = append(results, res)
	}

	// Aggregate across iterations
	var agg experiment.Result
	agg.Experiment = cfg.Name
	agg.Timestamp = time.Now()

	var totalThroughput float64
	var totalAvgLat time.Duration
	var totalP50 time.Duration
	var totalP95 time.Duration
	var totalP99 time.Duration
	var maxPeakMem uint64
	var totalGCCount uint32
	var totalGCPause time.Duration
	var totalCPU float64

	var maxQueueDepth int
	var totalTimeToCollapse time.Duration

	for _, res := range results {
		totalThroughput += res.Throughput
		totalAvgLat += res.AverageLatency
		totalP50 += res.P50Latency
		totalP95 += res.P95Latency
		totalP99 += res.P99Latency
		if res.PeakMemoryBytes > maxPeakMem {
			maxPeakMem = res.PeakMemoryBytes
		}
		totalGCCount += res.GCCount
		totalGCPause += res.GCPauseDuration
		totalCPU += res.CPUUtilization

		if res.PeakQueueDepth > maxQueueDepth {
			maxQueueDepth = res.PeakQueueDepth
		}
		totalTimeToCollapse += res.TimeToCollapse
	}

	n := float64(iterations)
	agg.Throughput = totalThroughput / n
	agg.AverageLatency = time.Duration(float64(totalAvgLat) / n)
	agg.P50Latency = time.Duration(float64(totalP50) / n)
	agg.P95Latency = time.Duration(float64(totalP95) / n)
	agg.P99Latency = time.Duration(float64(totalP99) / n)
	agg.PeakMemoryBytes = maxPeakMem
	agg.GCCount = uint32(float64(totalGCCount) / n)
	agg.GCPauseDuration = time.Duration(float64(totalGCPause) / n)
	agg.CPUUtilization = totalCPU / n
	agg.PeakQueueDepth = maxQueueDepth
	agg.TimeToCollapse = time.Duration(float64(totalTimeToCollapse) / n)

	if r.store != nil {
		if err := r.store.Save(cfg, agg); err != nil {
			return agg, fmt.Errorf("failed to save benchmark results: %w", err)
		}
	}

	return agg, nil
}