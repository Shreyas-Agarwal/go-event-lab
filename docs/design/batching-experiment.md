# Batching Experiment

**Author:** Shreyas Agarwal

**Status:** Proposed

**Last Updated:** 2026-06-24

## Summary

This experiment evaluates how batching affects throughput, latency, and resource utilization.

## Goals

- Measure batching efficiency.
- Quantify throughput gains.
- Understand latency costs.

## Non-Goals

- Distributed batching.
- Broker-specific optimizations.

## Background

Batching reduces per-event overhead by amortizing processing costs across multiple events.

However, batching also introduces latency because events must wait for a batch to form.

This experiment measures that tradeoff.

## Proposed Design

Batch Sizes:

```text
1
10
100
1000
```

Pipeline:

```text
Generator
    ↓
Batch Aggregator
    ↓
Workers
```

Hypothesis:

```text
Throughput improves as batch size increases, but latency grows due to batch formation delays.
```

## Metrics Collected

- Throughput
- P50 latency
- P95 latency
- P99 latency
- CPU utilization
- Peak memory usage

## Success Metrics

Determine:

- Optimal batch size
- Throughput improvement curve
- Latency penalty curve

## Alternatives Considered

### Fixed batch-only architecture

Rejected because comparison against non-batched processing is required.

## Future Work

- Adaptive batching
- Time-window batching
- Hybrid batching strategies
