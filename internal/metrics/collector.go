package metrics

import (
	"sync"
	"time"
)

// Shard holds metric logs for a single worker to avoid CPU cache bouncing.
type Shard struct {
	mu          sync.Mutex
	latencies   []time.Duration
	count       int64
	isRecording bool
}

// Record records a latency value if recording is active.
func (s *Shard) Record(latency time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.isRecording {
		return
	}
	s.count++
	// Cap the buffer size to 100,000 per shard to prevent potential OOMs during long high-throughput runs.
	if len(s.latencies) < 100000 {
		s.latencies = append(s.latencies, latency)
	}
}

// IncrementCount increments the event count without recording latency.
func (s *Shard) IncrementCount() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.isRecording {
		return
	}
	s.count++
}

// Collector aggregates metrics across multiple worker shards.
type Collector struct {
	shards []*Shard
	start  time.Time
	end    time.Time
}

// NewCollector constructs a Collector with a shard for each worker.
func NewCollector(numWorkers int) *Collector {
	if numWorkers <= 0 {
		numWorkers = 1
	}
	shards := make([]*Shard, numWorkers)
	for i := range shards {
		shards[i] = &Shard{
			latencies: make([]time.Duration, 0, 10000),
		}
	}
	return &Collector{shards: shards}
}

// GetShard retrieves the shard assigned to a worker ID.
func (c *Collector) GetShard(workerID int) *Shard {
	if workerID >= 0 && workerID < len(c.shards) {
		return c.shards[workerID]
	}
	return nil
}

// Start enables recording of metrics.
func (c *Collector) Start() {
	c.start = time.Now()
	for _, s := range c.shards {
		s.mu.Lock()
		s.isRecording = true
		s.mu.Unlock()
	}
}

// Stop disables recording of metrics.
func (c *Collector) Stop() {
	c.end = time.Now()
	for _, s := range c.shards {
		s.mu.Lock()
		s.isRecording = false
		s.mu.Unlock()
	}
}

// Results gathers and summarizes metrics across all shards.
func (c *Collector) Results() (throughput float64, avg time.Duration, p50, p95, p99 time.Duration, totalCount int64) {
	var allLatencies []time.Duration
	var totalSum time.Duration

	for _, s := range c.shards {
		s.mu.Lock()
		totalCount += s.count
		allLatencies = append(allLatencies, s.latencies...)
		for _, l := range s.latencies {
			totalSum += l
		}
		s.mu.Unlock()
	}

	duration := c.end.Sub(c.start)
	throughput = CalculateThroughput(totalCount, duration)

	if len(allLatencies) > 0 {
		avg = totalSum / time.Duration(len(allLatencies))
		p50, p95, p99 = CalculatePercentiles(allLatencies)
	}

	return
}
