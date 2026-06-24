package processor

import (
	"context"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

// DelayProcessor simulates a slow consumer by blocking for a configured duration per event.
type DelayProcessor struct {
	delay time.Duration
}

// NewDelayProcessor creates a new DelayProcessor.
func NewDelayProcessor(delay time.Duration) *DelayProcessor {
	return &DelayProcessor{delay: delay}
}

// Process implements the Processor interface. It blocks for p.delay duration.
// For sub-millisecond delays, it uses a busy spin to bypass coarse OS scheduling ticks.
func (p *DelayProcessor) Process(ctx context.Context, ev event.Event) error {
	if p.delay <= 0 {
		return nil
	}

	if ctx.Err() != nil {
		return ctx.Err()
	}

	// For sub-millisecond durations (< 1ms), busy spin-wait to achieve microsecond-precision
	if p.delay < time.Millisecond {
		start := time.Now()
		for time.Since(start) < p.delay {
			// Periodically check context cancellation to avoid hanging
			if ctx.Err() != nil {
				return ctx.Err()
			}
		}
		return nil
	}

	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-time.After(p.delay):
		return nil
	}
}
