# Worker Pool Experiment

**Author:** Shreyas Agarwal

**Status:** Proposed

**Last Updated:** 2026-06-24

## Summary

This experiment investigates how throughput and latency change as worker count increases.

The objective is to identify the point at which additional workers cease to provide meaningful throughput improvements.

## Goals

- Measure worker-pool scalability.
- Identify saturation points.
- Observe scheduler behavior.
- Establish baseline concurrency characteristics.

## Non-Goals

- Distributed processing.
- Network communication.
- Broker-based architectures.

## Background

Worker pools are among the most common concurrency patterns in Go.

A common assumption is that increasing worker count increases throughput. In practice, scheduling overhead, contention, and memory pressure eventually limit scalability.

This experiment quantifies that relationship.

## Proposed Design

Configuration:

```text
Workers:
1
2
4
8
16
32
64
```

Workload:

```text
Synthetic Event Stream
Fixed Payload Size
Fixed Producer Rate
```

Execution:

```text
Generator
    ↓
Queue
    ↓
Worker Pool
    ↓
No-op Processor
```

Hypothesis:

```text
Throughput increases with worker count until worker count approaches available CPU resources, after which gains diminish or reverse.
```

## Metrics Collected

- Throughput
- P50 latency
- P95 latency
- P99 latency
- CPU utilization
- Peak memory usage

## Success Metrics

The experiment successfully identifies:

- Saturation point
- Maximum throughput
- Optimal worker count

## Alternatives Considered

### Dynamic worker scaling

Rejected because variable worker counts complicate interpretation.

## Future Work

- CPU-bound workloads
- Memory-bound workloads
- Mixed workloads
