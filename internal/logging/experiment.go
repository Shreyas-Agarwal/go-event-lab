package logging

import "log/slog"


const (
	FieldExperiment   = "experiment"
	FieldRunID        = "run_id"
	FieldWorkers      = "workers"
	FieldBatchSize    = "batch_size"
	FieldQueueSize    = "queue_capacity"
	FieldPayloadSize  = "payload_size"
	FieldThroughput   = "throughput"
	FieldLatencyP95   = "p95_latency"
	FieldGenerator    = "generator"
)

// ExperimentAttrs groups metadata and run configurations for an experiment.
type ExperimentAttrs struct {
	Name          string
	RunID         string
	Workers       int
	QueueCapacity int
	BatchSize     int
	PayloadSize   int
	Generator     string
}

// ExperimentLogger returns a logger configured with the non-zero fields of ExperimentAttrs.
func ExperimentLogger(logger *slog.Logger, attrs ExperimentAttrs) *slog.Logger {
	var args []any
	if attrs.Name != "" {
		args = append(args, slog.String(FieldExperiment, attrs.Name))
	}
	if attrs.RunID != "" {
		args = append(args, slog.String(FieldRunID, attrs.RunID))
	}
	if attrs.Workers > 0 {
		args = append(args, slog.Int(FieldWorkers, attrs.Workers))
	}
	if attrs.QueueCapacity > 0 {
		args = append(args, slog.Int(FieldQueueSize, attrs.QueueCapacity))
	}
	if attrs.BatchSize > 0 {
		args = append(args, slog.Int(FieldBatchSize, attrs.BatchSize))
	}
	if attrs.PayloadSize > 0 {
		args = append(args, slog.Int(FieldPayloadSize, attrs.PayloadSize))
	}
	if attrs.Generator != "" {
		args = append(args, slog.String(FieldGenerator, attrs.Generator))
	}
	return logger.With(args...)
}

// WithExperiment is a convenience helper to add experiment name and run ID to the logger.
func WithExperiment(logger *slog.Logger, name string, runID string) *slog.Logger {
	return logger.With(
		slog.String(FieldExperiment, name),
		slog.String(FieldRunID, runID),
	)
}