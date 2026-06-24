package queuecapacity

import (
	"context"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/generator"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/metrics"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/processor"
	"github.com/Shreyas-Agarwal/go-event-lab/internal/queue"
)

// Experiment implements the queue capacity buffer benchmark.
type Experiment struct{}

// NewExperiment constructs a queuecapacity Experiment.
func NewExperiment() *Experiment {
	return &Experiment{}
}

// Name returns the name of this experiment.
func (e *Experiment) Name() string {
	return "queue-capacity"
}

// Run executes the pipeline under various queue capacity configurations.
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

	// Sub-millisecond delay to create overload: 8 workers * (1 / 50µs) = 160,000 events/sec consumer capacity
	proc := processor.NewDelayProcessor(50 * time.Microsecond)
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

				if cfg.DisableMetrics || cfg.DisableTimestamps || cfg.UseStaticGenerator {
					shard.IncrementCount()
				} else {
					shard.Record(time.Since(ev.Timestamp))
				}
			}
		}(i)
	}

	var peakQueueDepth int32
	stopSampling := make(chan struct{})
	var samplingWg sync.WaitGroup
	samplingWg.Add(1)

	// Queue depth sampler to verify queue fills under load
	go func() {
		defer samplingWg.Done()
		ticker := time.NewTicker(2 * time.Millisecond)
		defer ticker.Stop()
		for {
			select {
			case <-stopSampling:
				return
			case <-ticker.C:
				depth := int32(q.Length())
				for {
					curr := atomic.LoadInt32(&peakQueueDepth)
					if depth <= curr {
						break
					}
					if atomic.CompareAndSwapInt32(&peakQueueDepth, curr, depth) {
						break
					}
				}
			}
		}
	}()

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
		close(stopSampling)
		samplingWg.Wait()
		return experiment.Result{}, ctx.Err()
	case <-time.After(cfg.Warmup):
	}

	// Measurement
	coll.Start()
	select {
	case <-ctx.Done():
		close(stopSampling)
		samplingWg.Wait()
		return experiment.Result{}, ctx.Err()
	case <-time.After(cfg.Duration):
	}
	coll.Stop()

	// Teardown
	close(stopSampling)
	samplingWg.Wait()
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
		PeakQueueDepth: int(atomic.LoadInt32(&peakQueueDepth)),
		Timestamp:      time.Now(),
	}, nil
}
