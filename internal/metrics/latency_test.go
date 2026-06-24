package metrics

import (
	"testing"
	"time"
)

func TestCalculatePercentiles_Deterministic(t *testing.T) {
	// Dataset: [1..10]
	dataset := []time.Duration{
		1 * time.Millisecond,
		2 * time.Millisecond,
		3 * time.Millisecond,
		4 * time.Millisecond,
		5 * time.Millisecond,
		6 * time.Millisecond,
		7 * time.Millisecond,
		8 * time.Millisecond,
		9 * time.Millisecond,
		10 * time.Millisecond,
	}

	p50, p95, p99 := CalculatePercentiles(dataset)

	// Nearest-Rank indices:
	// - idx50: 10 / 2 = 5 -> dataset[5] = 6ms
	// - idx95: int(10 * 0.95) = 9 -> dataset[9] = 10ms
	// - idx99: int(10 * 0.99) = 9 -> dataset[9] = 10ms
	if p50 != 6*time.Millisecond {
		t.Errorf("expected P50 = 6ms, got %v", p50)
	}
	if p95 != 10*time.Millisecond {
		t.Errorf("expected P95 = 10ms, got %v", p95)
	}
	if p99 != 10*time.Millisecond {
		t.Errorf("expected P99 = 10ms, got %v", p99)
	}
}

func TestCalculatePercentiles_SingleElement(t *testing.T) {
	dataset := []time.Duration{5 * time.Second}
	p50, p95, p99 := CalculatePercentiles(dataset)

	if p50 != 5*time.Second || p95 != 5*time.Second || p99 != 5*time.Second {
		t.Errorf("expected all percentiles to be 5s, got p50=%v, p95=%v, p99=%v", p50, p95, p99)
	}
}

func TestCalculatePercentiles_Empty(t *testing.T) {
	p50, p95, p99 := CalculatePercentiles(nil)
	if p50 != 0 || p95 != 0 || p99 != 0 {
		t.Errorf("expected 0 for empty slice, got p50=%v, p95=%v, p99=%v", p50, p95, p99)
	}
}
