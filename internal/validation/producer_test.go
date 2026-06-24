package validation

import (
	"context"
	"strconv"
	"testing"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/generator"
)

// TestGeneratorLimits measures actual generator rates for 100k, 500k, 1M, and Unbounded rates.
func TestGeneratorLimits(t *testing.T) {
	rates := []int{100000, 500000, 1000000, 0} // 0 is unbounded

	for _, rate := range rates {
		ctx, cancel := context.WithTimeout(context.Background(), 200*time.Millisecond)
		gen := generator.NewSyntheticGenerator(rate, 64)
		count := 0
		start := time.Now()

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
		cancel()

		elapsed := time.Since(start)
		actualRate := float64(count) / elapsed.Seconds()
		rateName := "unbounded"
		if rate > 0 {
			rateName = strconv.Itoa(rate)
		}
		t.Logf("Configured Rate: %s | Actual Rate: %.2f events/sec | Total Generated: %d", rateName, actualRate, count)
	}
}
