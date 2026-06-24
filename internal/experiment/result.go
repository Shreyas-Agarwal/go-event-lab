package experiment

import "time"

type Result struct {
	Experiment string `json:"experiment"`

	Throughput float64 `json:"throughput"`

	AverageLatency time.Duration `json:"average_latency"`

	P50Latency time.Duration `json:"p50_latency"`
	P95Latency time.Duration `json:"p95_latency"`
	P99Latency time.Duration `json:"p99_latency"`

	PeakMemoryBytes uint64 `json:"peak_memory_bytes"`

	GCCount         uint32        `json:"gc_count"`
	GCPauseDuration time.Duration `json:"gc_pause_duration"`
	CPUUtilization  float64       `json:"cpu_utilization"`

	// Experiment-specific metrics
	PeakQueueDepth int           `json:"peak_queue_depth"`
	TimeToCollapse time.Duration `json:"time_to_collapse"`

	Timestamp time.Time `json:"timestamp"`
}

// RunMetadata captures details of the environment in which the benchmark was run.
type RunMetadata struct {
	RunID     string    `json:"run_id"`
	OS        string    `json:"os"`
	Arch      string    `json:"arch"`
	GoVersion string    `json:"go_version"`
	NumCPU    int       `json:"num_cpu"`
	Timestamp time.Time `json:"timestamp"`
}

// BenchmarkResult wraps all information about an experiment run.
type BenchmarkResult struct {
	Experiment string      `json:"experiment"`
	Timestamp  time.Time   `json:"timestamp"`
	Metadata   RunMetadata `json:"metadata"`
	Config     Config      `json:"config"`
	Results    Result      `json:"results"`
}