# Experiment Framework Design

**Author:** Shreyas Agarwal

**Status:** Proposed

**Last Updated:** 2026-06-24

## Summary

This document defines the core experiment execution framework used throughout go-event-lab.

The framework provides a standardized mechanism for configuring, executing, measuring, and persisting benchmark experiments.

All experiments in the repository shall execute through this framework.

## Goals

- Provide a repeatable benchmark execution model.
- Ensure benchmark results are comparable.
- Separate experiment definition from execution.
- Capture experiment configuration alongside results.
- Support future experiment types without framework changes.

## Non-Goals

- Distributed execution.
- Scheduling systems.
- Cloud-native orchestration.
- Real-time dashboards.
- Production workload management.

## Background

A benchmark result is only useful when its execution conditions are known and reproducible.

Experiments such as worker-pool scaling and queue-capacity analysis require identical execution semantics so that results can be compared over time.

The framework exists to standardize those semantics.

## Proposed Design

Experiment lifecycle:

```text
Initialize
    ↓
Warmup
    ↓
Measurement
    ↓
Result Collection
    ↓
Persistence
```

Core abstractions:

```go
type Experiment interface {
    Name() string
    Run(context.Context) Result
}
```

```go
type ExperimentConfig struct {
    Name          string

    Duration      time.Duration
    Warmup        time.Duration
    Iterations    int

    ProducerRate  int
    WorkerCount   int
    QueueCapacity int
    PayloadSize   int
    BatchSize     int
}
```

```go
type Result struct {
    Throughput       float64
    AverageLatency   time.Duration
    P50Latency       time.Duration
    P95Latency       time.Duration
    P99Latency       time.Duration

    PeakMemoryBytes  uint64
    GCCount          uint32
    GCPauseDuration  time.Duration
}
```

## Success Metrics

The framework is considered successful when:

- Multiple experiment types can execute without modification.
- Results remain reproducible.
- Experiment metadata is preserved.
- Results can be analyzed independently of execution.

## Alternatives Considered

### Experiment-specific execution models

Rejected because benchmark comparisons become unreliable.

## Future Work

- Statistical significance testing.
- Automated comparison reports.
- DuckDB-backed analysis.
- Experiment result visualization.
