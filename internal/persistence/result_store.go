package persistence

import (
	"github.com/Shreyas-Agarwal/go-event-lab/internal/experiment"
)

// ResultStore defines the interface for persisting benchmark results.
type ResultStore interface {
	Save(cfg experiment.Config, res experiment.Result) error
}
