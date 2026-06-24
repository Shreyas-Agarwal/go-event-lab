package processor

import (
	"context"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

// NoOpProcessor is a processor that discards events immediately.
type NoOpProcessor struct{}

func NewNoOpProcessor() *NoOpProcessor {
	return &NoOpProcessor{}
}

func (p *NoOpProcessor) Process(ctx context.Context, ev event.Event) error {
	return nil
}
