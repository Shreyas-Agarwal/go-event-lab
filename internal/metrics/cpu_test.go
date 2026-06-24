package metrics

import (
	"runtime"
	"sync"
	"testing"
	"time"
)

func TestCPUTracker_Sleep(t *testing.T) {
	tracker := StartCPUTracker()
	time.Sleep(100 * time.Millisecond)
	cpu := tracker.Stop()

	// Idle sleep should consume minimal CPU (typically < 5%)
	t.Logf("Sleep CPU utilization: %.2f%%", cpu)
	if cpu > 15.0 {
		t.Errorf("expected idle sleep CPU to be low, got %.2f%%", cpu)
	}
}

func TestCPUTracker_BusyLoop(t *testing.T) {
	tracker := StartCPUTracker()

	var wg sync.WaitGroup
	cores := runtime.NumCPU()
	stop := make(chan struct{})

	// Spawn busy goroutines across all logical cores to maximize CPU usage
	for i := 0; i < cores; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-stop:
					return
				default:
					// Burn CPU cycles
					_ = 12345.67 * 890.12
				}
			}
		}()
	}

	time.Sleep(100 * time.Millisecond)
	close(stop)
	wg.Wait()

	cpu := tracker.Stop()
	t.Logf("Busy loop CPU utilization: %.2f%%", cpu)

	// CPU utilization should be high
	if cpu < 15.0 {
		t.Errorf("expected busy loop CPU utilization to be significant, got %.2f%%", cpu)
	}
}
