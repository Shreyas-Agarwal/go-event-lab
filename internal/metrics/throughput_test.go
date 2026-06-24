package metrics

import (
	"testing"
	"time"
)

func TestCalculateThroughput_Deterministic(t *testing.T) {
	// 1000 events in 2 seconds -> 500 events/sec
	tp := CalculateThroughput(1000, 2*time.Second)
	if tp != 500.0 {
		t.Errorf("expected throughput 500.0, got %.2f", tp)
	}
}

func TestCalculateThroughput_Fractional(t *testing.T) {
	// 1000 events in 1.5 seconds -> 666.6666... events/sec
	tp := CalculateThroughput(1000, 1500*time.Millisecond)
	expected := 1000.0 / 1.5
	if tp != expected {
		t.Errorf("expected throughput %f, got %f", expected, tp)
	}
}

func TestCalculateThroughput_ZeroDuration(t *testing.T) {
	// Duration <= 0 must return 0.0 (preventing division-by-zero or infinite rates)
	tp := CalculateThroughput(1000, 0)
	if tp != 0.0 {
		t.Errorf("expected 0.0 for zero duration, got %f", tp)
	}

	tpNeg := CalculateThroughput(1000, -1*time.Second)
	if tpNeg != 0.0 {
		t.Errorf("expected 0.0 for negative duration, got %f", tpNeg)
	}
}
