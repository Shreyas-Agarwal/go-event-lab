package experiment

import "time"

type Config struct {
	Name string

	Duration time.Duration
	Warmup time.Duration

	Iterations int

	ProducerRate int
	WorkerCount int

	QueueCapacity int
	PayloadSize int
	BatchSize int
	BatchFlushInterval time.Duration

	UseStaticGenerator bool
	DisableMetrics     bool
	DisableTimestamps  bool
}