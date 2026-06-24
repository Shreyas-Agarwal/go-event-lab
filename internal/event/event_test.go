package event

import (
	"testing"
	"time"
)

func TestEvent(t *testing.T) {
	ev := Event{
		ID:        "123",
		Timestamp: time.Now(),
		Type:      "test",
		Payload:   []byte("hello"),
	}

	if ev.ID != "123" {
		t.Errorf("expected ID 123, got %s", ev.ID)
	}
	if string(ev.Payload) != "hello" {
		t.Errorf("expected payload hello, got %s", string(ev.Payload))
	}
}
