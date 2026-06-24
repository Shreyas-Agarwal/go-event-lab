package queue

import (
	"context"
	"testing"

	"github.com/Shreyas-Agarwal/go-event-lab/internal/event"
)

func TestChannelQueue(t *testing.T) {
	q := NewChannelQueue(2)
	defer q.Close()

	if q.Capacity() != 2 {
		t.Errorf("expected capacity 2, got %d", q.Capacity())
	}

	ctx := context.Background()
	ev := event.Event{ID: "1"}

	err := q.Enqueue(ctx, ev)
	if err != nil {
		t.Fatalf("failed to enqueue: %v", err)
	}

	if q.Length() != 1 {
		t.Errorf("expected length 1, got %d", q.Length())
	}

	evOut, ok := q.Dequeue(ctx)
	if !ok {
		t.Fatalf("failed to dequeue")
	}

	if evOut.ID != "1" {
		t.Errorf("expected event ID 1, got %s", evOut.ID)
	}
}
