package event

import "time"

// Event represents the canonical event envelope used throughout the laboratory.
type Event struct {
	ID        string    `json:"id"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
	Payload   []byte    `json:"payload"`
}
