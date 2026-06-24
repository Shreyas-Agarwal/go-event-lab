package experiment

import (
	"testing"
	"time"
)

func TestConfigAndResultStructs(t *testing.T) {
	cfg := Config{
		Name:               "wp",
		Duration:           time.Second,
		Warmup:             time.Second,
		Iterations:         3,
		ProducerRate:       50,
		WorkerCount:        2,
		QueueCapacity:      10,
		PayloadSize:        100,
		BatchSize:          5,
		BatchFlushInterval: 10 * time.Millisecond,
	}

	if cfg.Name != "wp" || cfg.Iterations != 3 {
		t.Errorf("config mismatch: %+v", cfg)
	}

	res := Result{
		Experiment:      "wp",
		Throughput:      100.5,
		AverageLatency:  10 * time.Millisecond,
		PeakMemoryBytes: 2048,
		Timestamp:       time.Now(),
	}

	if res.Experiment != "wp" || res.Throughput != 100.5 {
		t.Errorf("result mismatch: %+v", res)
	}
}
