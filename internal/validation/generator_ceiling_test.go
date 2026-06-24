package validation

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/generator"
)

// TestGeneratorCeilingSweep evaluates maximum generator throughput under various worker and rate limits.
func TestGeneratorCeilingSweep(t *testing.T) {
	workerCounts := []int{1, 4, 16}
	rates := []int{100000, 500000, 1000000, 0} // 0 is unbounded

	for _, wc := range workerCounts {
		for _, rate := range rates {
			gen := generator.NewSyntheticGenerator(rate, 64)
			ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)

			var wg sync.WaitGroup
			var totalGenerated int64

			start := time.Now()
			for w := 0; w < wc; w++ {
				wg.Add(1)
				go func() {
					defer wg.Done()
					var count int64
					for {
						if ctx.Err() != nil {
							break
						}
						_, err := gen.Generate(ctx)
						if err != nil {
							break
						}
						count++
					}
					atomic.AddInt64(&totalGenerated, count)
				}()
			}
			wg.Wait()
			cancel()

			elapsed := time.Since(start)
			throughput := float64(totalGenerated) / elapsed.Seconds()
			rateStr := "unlimited"
			if rate > 0 {
				rateStr = strconv.Itoa(rate)
			}
			t.Logf("Workers: %d | Target Rate: %s | Actual Throughput: %.2f ops/sec | Total: %d", wc, rateStr, throughput, totalGenerated)
		}
	}
}
