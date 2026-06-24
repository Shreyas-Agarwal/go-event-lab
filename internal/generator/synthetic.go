package generator

import (
	"context"
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

// SyntheticGenerator generates events at a configured rate and payload size.
type SyntheticGenerator struct {
	rate              int
	payloadSize       int
	seq               int64
	startTime         time.Time
	startOnce         sync.Once
	disableTimestamps bool
}

// NewSyntheticGenerator creates a new SyntheticGenerator.
func NewSyntheticGenerator(rate int, payloadSize int) *SyntheticGenerator {
	return &SyntheticGenerator{
		rate:        rate,
		payloadSize: payloadSize,
	}
}

// WithDisableTimestamps configures whether timestamp generation is disabled.
func (g *SyntheticGenerator) WithDisableTimestamps(disable bool) *SyntheticGenerator {
	g.disableTimestamps = disable
	return g
}

// Generate implements the Generator interface.
func (g *SyntheticGenerator) Generate(ctx context.Context) (event.Event, error) {
	if ctx.Err() != nil {
		return event.Event{}, ctx.Err()
	}

	seq := atomic.AddInt64(&g.seq, 1) - 1
	g.startOnce.Do(func() {
		g.startTime = time.Now()
	})

	// Throttling: target time is offset from start based on sequence number
	if g.rate > 0 {
		targetTime := g.startTime.Add(time.Duration(seq) * time.Second / time.Duration(g.rate))
		now := time.Now()
		if now.Before(targetTime) {
			select {
			case <-ctx.Done():
				return event.Event{}, ctx.Err()
			case <-time.After(targetTime.Sub(now)):
			}
		}
	}

	payload := make([]byte, g.payloadSize)

	ts := time.Now()
	if g.disableTimestamps {
		ts = time.Time{}
	}

	return event.Event{
		ID:        strconv.FormatInt(seq, 10),
		Timestamp: ts,
		Type:      "synthetic",
		Payload:   payload,
	}, nil
}
