package queue

import (
	"context"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

// Queue defines a unified queue interface for routing events during experiments.
type Queue interface {
	Enqueue(ctx context.Context, ev event.Event) error
	Dequeue(ctx context.Context) (event.Event, bool)
	Length() int
	Capacity() int
	Close() error
}
