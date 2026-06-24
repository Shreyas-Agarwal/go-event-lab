package benchmark

import (
	"context"
	"runtime"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/metrics"
)

// Executor defines the interface to execute an experiment.
type Executor interface {
	Execute(
		ctx context.Context,
		exp experiment.Experiment,
		cfg experiment.Config,
	) (experiment.Result, error)
}

// DefaultExecutor executes an experiment while tracking CPU, Peak Memory, and GC stats.
type DefaultExecutor struct{}

// NewDefaultExecutor constructs a DefaultExecutor.
func NewDefaultExecutor() *DefaultExecutor {
	return &DefaultExecutor{}
}

// Execute runs the experiment and populates resource utilization metrics.
func (e *DefaultExecutor) Execute(
	ctx context.Context,
	exp experiment.Experiment,
	cfg experiment.Config,
) (experiment.Result, error) {
	// Baseline memory
	runtime.GC()

	var startMem runtime.MemStats
	runtime.ReadMemStats(&startMem)

	memTracker := metrics.NewMemTracker()
	memTracker.Start()

	cpuTracker := metrics.StartCPUTracker()

	res, err := exp.Run(ctx, cfg)
	if err != nil {
		memTracker.Stop()
		return experiment.Result{}, err
	}

	cpuUtil := cpuTracker.Stop()
	peakMem := memTracker.Stop()

	var endMem runtime.MemStats
	runtime.ReadMemStats(&endMem)

	// Populate collected statistics
	res.PeakMemoryBytes = peakMem
	res.GCCount = endMem.NumGC - startMem.NumGC
	res.GCPauseDuration = time.Duration(endMem.PauseTotalNs - startMem.PauseTotalNs)
	res.CPUUtilization = cpuUtil

	return res, nil
}