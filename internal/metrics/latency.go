package metrics

import (
	"sort"
	"time"
)

// CalculatePercentiles calculates the average, P50, P95, and P99 latencies.
//
// Percentile Algorithm: Nearest-Rank
//
// The nearest-rank algorithm is used to determine percentiles without interpolation.
// Sorting: Latencies are sorted in ascending order.
// Rank Calculation:
// - P50 index = n / 2 (equivalent to floor of n * 0.50).
// - P95 index = int(n * 0.95) (floor of n * 0.95).
// - P99 index = int(n * 0.99) (floor of n * 0.99).
//
// Index Clamping: Target indices are clamped between 0 and n-1 to prevent boundary overflows.
// Interpolation Method: None (Nearest-Rank returns exact elements present in the dataset).
func CalculatePercentiles(latencies []time.Duration) (p50, p95, p99 time.Duration) {
	n := len(latencies)
	if n == 0 {
		return 0, 0, 0
	}

	sort.Slice(latencies, func(i, j int) bool {
		return latencies[i] < latencies[j]
	})

	idx50 := n / 2
	idx95 := int(float64(n) * 0.95)
	idx99 := int(float64(n) * 0.99)

	if idx50 >= n {
		idx50 = n - 1
	}
	if idx95 >= n {
		idx95 = n - 1
	}
	if idx99 >= n {
		idx99 = n - 1
	}

	return latencies[idx50], latencies[idx95], latencies[idx99]
}
