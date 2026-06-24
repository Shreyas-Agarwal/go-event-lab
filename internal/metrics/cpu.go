package metrics

import (
	"runtime"
	"syscall"
	"time"
)

// CPUTracker measures process CPU usage over an interval.
type CPUTracker struct {
	startUsage syscall.Rusage
	startTime  time.Time
}

// StartCPUTracker initializes tracking of CPU consumption.
func StartCPUTracker() *CPUTracker {
	t := &CPUTracker{startTime: time.Now()}
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &t.startUsage)
	return t
}

// Stop returns CPU utilization as a percentage (e.g. 85.5 means 85.5% CPU used across all cores).
func (t *CPUTracker) Stop() float64 {
	var endUsage syscall.Rusage
	_ = syscall.Getrusage(syscall.RUSAGE_SELF, &endUsage)
	elapsed := time.Since(t.startTime).Seconds()
	if elapsed <= 0 {
		return 0
	}

	userStart := float64(t.startUsage.Utime.Sec) + float64(t.startUsage.Utime.Usec)/1e6
	userEnd := float64(endUsage.Utime.Sec) + float64(endUsage.Utime.Usec)/1e6
	sysStart := float64(t.startUsage.Stime.Sec) + float64(t.startUsage.Stime.Usec)/1e6
	sysEnd := float64(endUsage.Stime.Sec) + float64(endUsage.Stime.Usec)/1e6

	cpuTime := (userEnd - userStart) + (sysEnd - sysStart)
	numCPU := float64(runtime.NumCPU())

	return (cpuTime / elapsed) * 100 / numCPU
}
