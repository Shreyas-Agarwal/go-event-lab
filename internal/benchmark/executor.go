package benchmark

import (
	"context"

	"github.com/shreyasagarwal/go-event-lab/internal/experiment"
)

type Executor interface {
	Execute(
		ctx context.Context,
		exp experiment.Experiment,
		cfg experiment.Config,
	) (experiment.Result, error)
}