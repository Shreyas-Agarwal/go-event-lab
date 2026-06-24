package backpressure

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

// Experiment implements the backpressure overload benchmark.
type Experiment struct{}

// NewExperiment constructs a backpressure Experiment.
func NewExperiment() *Experiment {
	return &Experiment{}
}

// Name returns the name of this experiment.
func (e *Experiment) Name() string {
	return "backpressure"
}

// Run executes the pipeline under overload conditions to measure backpressure.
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

	// Delay to limit total consumer capacity to 20k events/sec across all workers
	// Each worker's processing delay = workerCount / 20000 seconds
	consumerDelay := time.Duration(cfg.WorkerCount) * time.Second / 20000
	proc := processor.NewDelayProcessor(consumerDelay)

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

	startTime := time.Now()
	var peakQueueDepth int32
	var timeToCollapseNs int64
	var collapsed int32 // atomic boolean

	stopSampling := make(chan struct{})
	samplingWg := sync.WaitGroup{}
	samplingWg.Add(1)

	// Start queue depth sampler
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

				if q.Capacity() > 0 && depth >= int32(q.Capacity()) && atomic.CompareAndSwapInt32(&collapsed, 0, 1) {
					atomic.StoreInt64(&timeToCollapseNs, int64(time.Since(startTime)))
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
		TimeToCollapse: time.Duration(atomic.LoadInt64(&timeToCollapseNs)),
		Timestamp:      time.Now(),
	}, nil
}
