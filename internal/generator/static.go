package generator

import (
	"context"
	"time"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

var staticPayload [1024]byte

// StaticGenerator reuses a static payload buffer, has no timestamps, no string formatting, and produces zero allocations.
type StaticGenerator struct{}

// NewStaticGenerator creates a new StaticGenerator.
func NewStaticGenerator() *StaticGenerator {
	return &StaticGenerator{}
}

// Generate implements the Generator interface. It yields the pre-allocated static payload.
func (g *StaticGenerator) Generate(ctx context.Context) (event.Event, error) {
	if ctx.Err() != nil {
		return event.Event{}, ctx.Err()
	}
	return event.Event{
		ID:        "",
		Timestamp: time.Time{},
		Type:      "static",
		Payload:   staticPayload[:],
	}, nil
}
