package benchmark

import (
	"context"

	"github.com/shreyasagarwal/go-event-lab/internal/experiment"
)

type Runner interface {
	Run(
		ctx context.Context,
		exp experiment.Experiment,
		cfg experiment.Config,
	) (experiment.Result, error)
}