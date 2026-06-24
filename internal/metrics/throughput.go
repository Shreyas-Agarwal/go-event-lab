package metrics

import "time"

// CalculateThroughput returns throughput in events per second.
func CalculateThroughput(count int64, duration time.Duration) float64 {
	if duration <= 0 {
		return 0
	}
	return float64(count) / duration.Seconds()
}
