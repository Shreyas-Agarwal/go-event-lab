package batching

import (
	"context"
	"sync"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/generator"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/metrics"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/processor"
)

// Experiment implements the batching efficiency benchmark.
type Experiment struct{}

// NewExperiment constructs a batching Experiment.
func NewExperiment() *Experiment {
	return &Experiment{}
}

// Name returns the name of this experiment.
func (e *Experiment) Name() string {
	return "batching"
}

// Run executes the pipeline with a batch aggregator.
func (e *Experiment) Run(ctx context.Context, cfg experiment.Config) (experiment.Result, error) {
	input := make(chan event.Event, cfg.QueueCapacity)
	output := make(chan []event.Event, cfg.QueueCapacity/cfg.BatchSize+1)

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

	// Start workers to consume batches
	for i := 0; i < cfg.WorkerCount; i++ {
		wg.Add(1)
		shard := coll.GetShard(i)
		go func(id int) {
			defer wg.Done()
			for {
				select {
				case <-workerCtx.Done():
					return
				case batch, ok := <-output:
					if !ok {
						return
					}
					for _, ev := range batch {
						_ = proc.Process(workerCtx, ev)
						if cfg.DisableMetrics || cfg.DisableTimestamps || cfg.UseStaticGenerator {
							shard.IncrementCount()
						} else {
							shard.Record(time.Since(ev.Timestamp))
						}
					}
				}
			}
		}(i)
	}

	// Start batch aggregator
	go RunBatchAggregator(workerCtx, input, output, cfg.BatchSize, cfg.BatchFlushInterval)

	// Start producer feeding input channel
	go func() {
		defer close(input)
		for {
			select {
			case <-workerCtx.Done():
				return
			default:
				ev, err := gen.Generate(workerCtx)
				if err != nil {
					return
				}
				select {
				case <-workerCtx.Done():
					return
				case input <- ev:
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

// RunBatchAggregator routes events from input channel to output channel in batches.
func RunBatchAggregator(
	ctx context.Context,
	input <-chan event.Event,
	output chan<- []event.Event,
	batchSize int,
	flushInterval time.Duration,
) {
	defer close(output)
	var batch []event.Event
	var timer *time.Timer
	var timerChan <-chan time.Time

	for {
		select {
		case <-ctx.Done():
			return
		case ev, ok := <-input:
			if !ok {
				if len(batch) > 0 {
					select {
					case <-ctx.Done():
					case output <- batch:
					}
				}
				return
			}

			if len(batch) == 0 && flushInterval > 0 {
				timer = time.NewTimer(flushInterval)
				timerChan = timer.C
			}

			batch = append(batch, ev)

			if len(batch) >= batchSize {
				if timer != nil {
					timer.Stop()
					timerChan = nil
				}
				select {
				case <-ctx.Done():
					return
				case output <- batch:
				}
				batch = nil
			}

		case <-timerChan:
			timerChan = nil
			if len(batch) > 0 {
				select {
				case <-ctx.Done():
					return
				case output <- batch:
				}
				batch = nil
			}
		}
	}
}

