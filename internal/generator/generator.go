package generator

import (
	"context"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

// Generator defines the interface for workload generation.
type Generator interface {
	Generate(ctx context.Context) (event.Event, error)
}
