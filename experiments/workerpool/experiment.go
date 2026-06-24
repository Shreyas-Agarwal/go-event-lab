package workerpool

import (
	"context"
	"sync"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/generator"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/metrics"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/processor"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/queue"
)

// Experiment implements the worker pool scaling benchmark.
type Experiment struct{}

// NewExperiment constructs a workerpool Experiment.
func NewExperiment() *Experiment {
	return &Experiment{}
}

// Name returns the name of this experiment.
func (e *Experiment) Name() string {
	return "worker-pool"
}

// Run executes the pipeline under worker-pool scaling conditions.
func (e *Experiment) Run(ctx context.Context, cfg experiment.Config) (experiment.Result, error) {
	q := queue.NewChannelQueue(cfg.QueueCapacity)
	defer q.Close()

	var gen generator.Generator
	if cfg.UseStaticGenerator {
		gen = generator.NewStaticGenerator()
	} else {
		gen = generator.NewSyntheticGenerator(cfg.ProducerRate, cfg.PayloadSize).
			WithDisableTimestamps(cfg.DisableTimestamps)
	}

	proc := processor.NewNoOpProcessor()
	coll := metrics.NewCollector(cfg.WorkerCount)

	workerCtx, cancelWorkers := context.WithCancel(ctx)
	defer cancelWorkers()

	var wg sync.WaitGroup

	// Start workers
	for i := 0; i < cfg.WorkerCount; i++ {
		wg.Add(1)
		shard := coll.GetShard(i)
		go func(id int) {
			defer wg.Done()
			for {
				ev, ok := q.Dequeue(workerCtx)
				if !ok {
					return
				}
				_ = proc.Process(workerCtx, ev)

				// Bypassing metrics latency calculation & memory allocation on flags
				if cfg.DisableMetrics || cfg.DisableTimestamps || cfg.UseStaticGenerator {
					shard.IncrementCount()
				} else {
					shard.Record(time.Since(ev.Timestamp))
				}
			}
		}(i)
	}

	// Start producer
	go func() {
		for {
			select {
			case <-workerCtx.Done():
				return
			default:
				ev, err := gen.Generate(workerCtx)
				if err != nil {
					return
				}
				if err := q.Enqueue(workerCtx, ev); err != nil {
					return
				}
			}
		}
	}()

	// Warmup
	select {
	case <-ctx.Done():
		return experiment.Result{}, ctx.Err()
	case <-time.After(cfg.Warmup):
	}

	// Measurement
	coll.Start()
	select {
	case <-ctx.Done():
		return experiment.Result{}, ctx.Err()
	case <-time.After(cfg.Duration):
	}
	coll.Stop()

	// Teardown
	cancelWorkers()
	wg.Wait()

	throughput, avgLat, p50, p95, p99, _ := coll.Results()

	return experiment.Result{
		Experiment:     e.Name(),
		Throughput:     throughput,
		AverageLatency: avgLat,
		P50Latency:     p50,
		P95Latency:     p95,
		P99Latency:     p99,
		Timestamp:      time.Now(),
	}, nil
}
