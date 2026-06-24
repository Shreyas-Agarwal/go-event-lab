package experiment

import "time"

type Result struct {
	Experiment string

	Throughput float64

	AverageLatency time.Duration

	P50Latency time.Duration
	P95Latency time.Duration
	P99Latency time.Duration

	PeakMemoryBytes uint64

	GCCount uint32

	Timstamp time.time
}