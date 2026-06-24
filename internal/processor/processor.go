package processor

import (
	"context"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

// Processor defines the interface for event processing.
type Processor interface {
	Process(ctx context.Context, ev event.Event) error
}
