package metrics

import (
	"testing"
	"time"
)

func TestCalculatePercentiles(t *testing.T) {
	latencies := []time.Duration{
		10 * time.Millisecond,
		20 * time.Millisecond,
		30 * time.Millisecond,
		40 * time.Millisecond,
		50 * time.Millisecond,
		60 * time.Millisecond,
		70 * time.Millisecond,
		80 * time.Millisecond,
		90 * time.Millisecond,
		100 * time.Millisecond,
	}

	p50, p95, p99 := CalculatePercentiles(latencies)

	if p50 != 60*time.Millisecond {
		t.Errorf("expected P50 60ms, got %v", p50)
	}
	if p95 != 100*time.Millisecond {
		t.Errorf("expected P95 100ms, got %v", p95)
	}
	if p99 != 100*time.Millisecond {
		t.Errorf("expected P99 100ms, got %v", p99)
	}
}

func TestCollector(t *testing.T) {
	coll := NewCollector(2)
	coll.Start()

	shard0 := coll.GetShard(0)
	shard1 := coll.GetShard(1)

	shard0.Record(10 * time.Millisecond)
	shard1.Record(20 * time.Millisecond)

	coll.Stop()

	tp, avg, p50, p95, p99, count := coll.Results()

	if count != 2 {
		t.Errorf("expected count 2, got %d", count)
	}
	if avg != 15*time.Millisecond {
		t.Errorf("expected avg 15ms, got %v", avg)
	}
	if tp <= 0 {
		t.Errorf("expected positive throughput, got %f", tp)
	}
	if p50 != 20*time.Millisecond {
		t.Errorf("expected p50 20ms, got %v", p50)
	}
	if p95 != 20*time.Millisecond {
		t.Errorf("expected p95 20ms, got %v", p95)
	}
	if p99 != 20*time.Millisecond {
		t.Errorf("expected p99 20ms, got %v", p99)
	}
}

func TestCollector_IncrementCount(t *testing.T) {
	coll := NewCollector(1)
	coll.Start()

	shard := coll.GetShard(0)
	shard.IncrementCount()

	coll.Stop()

	_, avg, p50, p95, p99, count := coll.Results()

	if count != 1 {
		t.Errorf("expected count 1, got %d", count)
	}
	if len(shard.latencies) != 0 {
		t.Errorf("expected 0 recorded latencies, got %d", len(shard.latencies))
	}
	if avg != 0 {
		t.Errorf("expected average latency 0 when not recorded, got %v", avg)
	}
	if p50 != 0 || p95 != 0 || p99 != 0 {
		t.Errorf("expected percentiles to be 0, got p50=%v, p95=%v, p99=%v", p50, p95, p99)
	}
}
