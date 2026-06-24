# ADR-0005: Benchmark Methodology

**Status:** Accepted

## Context

Benchmark results are only meaningful when measurement conditions are consistent.

Differences in warmup periods, execution duration, payload sizes, or worker counts can invalidate comparisons between experiments.

The project requires a repeatable methodology for collecting and comparing results.

## Decision

All benchmark experiments shall follow a standardized execution lifecycle.

Execution phases:

1. Initialization
2. Warmup
3. Measurement
4. Result Collection
5. Persistence

The benchmark framework shall record both results and experiment configuration.

Minimum experiment configuration:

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

Minimum recorded metrics:

- Throughput (events/sec)
- Average latency
- P50 latency
- P95 latency
- P99 latency
- Peak memory consumption
- Garbage collection count
- Garbage collection pause time

Default benchmark settings:

- Warmup: 30 seconds
- Measurement: 60 seconds
- Iterations: 5

Changes to benchmark methodology shall require modification of this ADR.

## Consequences

Positive:

- Results remain comparable across experiments.
- Historical findings remain reproducible.
- Benchmark data gains long-term value.

Negative:

- Experiment setup becomes more structured.
- Ad hoc measurements are discouraged.

## Alternatives Considered

### Allow each experiment to define its own methodology

Rejected because benchmark results become difficult to compare and interpret.

### Rely solely on Go benchmark tooling

Rejected because the project requires workload-specific metrics beyond standard microbenchmark capabilities.
