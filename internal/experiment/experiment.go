package experiment

import "context"

type Experiment interface {
	Name() string

	Run(
		ctx context.Context,
		cfg Config,
	) (Result, error)
}