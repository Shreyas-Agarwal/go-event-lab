package metrics

import (
	"runtime"
	"sync"
	"time"
)

// MemTracker monitors peak memory usage (HeapAlloc) in the background.
type MemTracker struct {
	maxAlloc uint64
	stop     chan struct{}
	done     chan struct{}
	mu       sync.Mutex
}

// NewMemTracker returns a new MemTracker.
func NewMemTracker() *MemTracker {
	return &MemTracker{
		stop: make(chan struct{}),
		done: make(chan struct{}),
	}
}

// Start spawns the monitoring goroutine.
func (m *MemTracker) Start() {
	go func() {
		defer close(m.done)
		ticker := time.NewTicker(50 * time.Millisecond)
		defer ticker.Stop()

		for {
			select {
			case <-m.stop:
				return
			case <-ticker.C:
				var ms runtime.MemStats
				runtime.ReadMemStats(&ms)
				m.mu.Lock()
				if ms.HeapAlloc > m.maxAlloc {
					m.maxAlloc = ms.HeapAlloc
				}
				m.mu.Unlock()
			}
		}
	}()
}

// Stop stops the background monitoring goroutine and returns peak memory (HeapAlloc) in bytes.
func (m *MemTracker) Stop() uint64 {
	close(m.stop)
	<-m.done
	m.mu.Lock()
	defer m.mu.Unlock()
	return m.maxAlloc
}
