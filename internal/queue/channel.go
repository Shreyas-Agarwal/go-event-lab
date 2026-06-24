package queue

import (
	"context"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

// ChannelQueue implements Queue using a buffered Go channel.
type ChannelQueue struct {
	ch chan event.Event
}

func NewChannelQueue(capacity int) *ChannelQueue {
	return &ChannelQueue{
		ch: make(chan event.Event, capacity),
	}
}

func (q *ChannelQueue) Enqueue(ctx context.Context, ev event.Event) error {
	select {
	case <-ctx.Done():
		return ctx.Err()
	case q.ch <- ev:
		return nil
	}
}

func (q *ChannelQueue) Dequeue(ctx context.Context) (event.Event, bool) {
	select {
	case <-ctx.Done():
		return event.Event{}, false
	case ev, ok := <-q.ch:
		return ev, ok
	}
}

func (q *ChannelQueue) Length() int {
	return len(q.ch)
}

func (q *ChannelQueue) Capacity() int {
	return cap(q.ch)
}

func (q *ChannelQueue) Close() error {
	close(q.ch)
	return nil
}
