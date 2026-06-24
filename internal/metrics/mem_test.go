package metrics

import (
	"runtime"
	"testing"
	"time"
)

var globalAllocation [][]byte

func TestMemTracker(t *testing.T) {
	// baseline garbage collection
	runtime.GC()

	// 1. Low allocation tracker run
	trackerLow := NewMemTracker()
	trackerLow.Start()
	time.Sleep(100 * time.Millisecond)
	peakLow := trackerLow.Stop()

	// 2. High allocation tracker run
	trackerHigh := NewMemTracker()
	trackerHigh.Start()

	// Allocate approx 20MB of heap space
	globalAllocation = make([][]byte, 20000)
	for i := 0; i < len(globalAllocation); i++ {
		globalAllocation[i] = make([]byte, 1024)
	}

	// Wait to ensure the ticker samples the high allocation
	time.Sleep(100 * time.Millisecond)
	peakHigh := trackerHigh.Stop()

	// Cleanup
	globalAllocation = nil
	runtime.GC()

	t.Logf("Low allocation peak: %d bytes | High allocation peak: %d bytes", peakLow, peakHigh)

	// High allocation peak must be strictly greater than baseline/low allocation peak
	if peakHigh <= peakLow {
		t.Errorf("expected high allocation peak (%d) to exceed low allocation peak (%d)", peakHigh, peakLow)
	}
}
