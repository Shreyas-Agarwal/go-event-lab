# Backpressure Experiment

**Author:** Shreyas Agarwal

**Status:** Proposed

**Last Updated:** 2026-06-24

## Summary

This experiment studies system behavior when event production exceeds processing capacity.

The objective is to understand queue growth, memory consumption, and eventual system degradation.

## Goals

- Observe backpressure formation.
- Measure queue growth.
- Quantify latency amplification.
- Identify collapse conditions.

## Non-Goals

- Fault tolerance.
- Distributed recovery.
- Broker replication.

## Background

Real-world event systems frequently experience temporary or sustained overload.

Understanding overload behavior is essential for designing resilient event-processing systems.

## Proposed Design

Configuration:

```text
Producer Rate:
100,000 events/sec

Consumer Capacity:
20,000 events/sec
```

Pipeline:

```text
Generator
    ↓
Queue
    ↓
Workers
```

Hypothesis:

```text
Queue depth and latency will increase non-linearly once producer throughput exceeds consumer throughput.
```

## Metrics Collected

- Queue depth
- Throughput
- Memory consumption
- Latency growth
- Time to collapse

## Success Metrics

Identify:

- Onset of instability
- Memory growth characteristics
- Latency amplification behavior

## Future Work

- Load shedding
- Rate limiting
- Adaptive worker pools
