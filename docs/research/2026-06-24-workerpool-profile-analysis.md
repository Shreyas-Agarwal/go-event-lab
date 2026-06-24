# Worker Pool Scaling: Profiling & Validation Analysis

**Date:** 2026-06-24
**Experiment:** Worker Pool Scaling
**Status:** Preliminary Findings with Follow-Up Validation

---

## Research Question

How does throughput scale as worker count increases in a Go event-processing pipeline?

---

## Experimental Setup

Pipeline:

Generator
→ Queue
→ Worker Pool
→ Metrics Collector

Baseline Configuration:

* Payload Size: 1 KB
* Queue Capacity: 10,000
* Worker Counts Tested: 1, 2, 4, 8, 16, 32, 64
* Duration: 10 seconds
* Warmup: 5 seconds
* Iterations: 3

---

## Baseline Results

| Workers | Throughput (events/sec) |
| ------- | ----------------------: |
| 1       |                 943,637 |
| 2       |                 971,263 |
| 4       |               1,004,439 |
| 8       |                 701,479 |
| 16      |                 538,520 |
| 32      |                 354,460 |
| 64      |                 209,851 |

Throughput increased modestly between one and four workers, then declined sharply as additional workers were introduced.

The result contradicted the initial expectation that throughput would continue increasing until CPU saturation was reached.

---

## CPU Profile Findings

Profiling was performed using Go pprof.

Largest contributors included:

| Function                | Observation            |
| ----------------------- | ---------------------- |
| runtime.procyieldAsm    | Scheduler contention   |
| runtime.futex           | Thread synchronization |
| runtime.selectgo        | Channel operations     |
| runtime.lock2 / unlock2 | Runtime locking        |
| runtime.gcDrain         | Garbage collection     |
| runtime.mallocgc        | Memory allocation      |

Notably absent from the profile:

* Processor business logic
* Application-specific computation

The majority of CPU time was consumed by runtime coordination mechanisms rather than useful work.

---

## Validation Experiment 1: Allocation Removal

### Configuration

Static Generator:

* No dynamic payload allocation
* No timestamp generation
* No ID generation
* No string formatting
* No garbage generation

### Results

| Workers | Throughput (events/sec) |
| ------- | ----------------------: |
| 1       |               6,068,318 |
| 4       |               3,840,167 |

### Interpretation

Removing allocations increased throughput by approximately six times.

This confirms that allocation pressure, garbage collection activity, and event construction overhead were major contributors to reduced throughput.

However, throughput degradation with increasing worker count remained visible.

Therefore allocation pressure alone cannot explain the worker scaling behavior.

---

## Validation Experiment 2: Metrics Removal

### Configuration

Synthetic Generator with:

* Metrics disabled
* Latency collection disabled

### Results

| Workers | Throughput (events/sec) |
| ------- | ----------------------: |
| 1       |               1,609,163 |
| 4       |               1,118,446 |

### Interpretation

Removing benchmark instrumentation increased throughput substantially.

This confirms that measurement itself imposes a meaningful cost.

However, the worker scaling curve remained negative.

Therefore benchmark instrumentation is not the primary explanation for throughput collapse.

---

## Validation Experiment 3: Allocation-Free + Metrics-Free

### Configuration

Static Generator

AND

Metrics disabled

### Results

| Workers | Throughput (events/sec) |
| ------- | ----------------------: |
| 1       |               5,906,691 |
| 4       |               2,894,503 |

### Interpretation

Even after removing:

* Allocations
* Garbage collection
* Timestamp generation
* Metrics collection

throughput still declined significantly when additional workers were introduced.

This is the strongest evidence collected so far.

The worker scaling behavior appears to be intrinsic to the queueing and synchronization architecture rather than an artifact of instrumentation.

---

## Queue Contention Evidence

The profile shows substantial cumulative time inside:

* ChannelQueue.Enqueue()
* ChannelQueue.Dequeue()
* runtime.selectgo()

The current architecture uses a single shared channel consumed by all workers.

Preliminary interpretation:

Single Queue

↓

Multiple Consumers

↓

Channel Contention

↓

Scheduler Coordination

↓

Reduced Throughput

As worker count increases, synchronization costs begin to dominate useful work.

---

## What Has Been Proven

### Supported by Evidence

1. Event allocation is expensive.
2. Garbage collection materially affects throughput.
3. Benchmark instrumentation affects throughput.
4. Removing allocation and instrumentation overhead does not eliminate throughput degradation.
5. Runtime synchronization becomes a dominant cost at high worker counts.

### Not Yet Proven

1. Shared channel contention is the root cause.
2. Alternative queue architectures improve scaling.
3. Per-worker queues scale better.
4. Lock-free queues scale better.

---

## Revised Hypotheses

### H1 — Shared Queue Contention

Current confidence: High

The shared channel is becoming a synchronization hotspot as worker count increases.

Predictions:

* Per-worker queues should improve scaling.
* Ring buffers should improve scaling.
* Lock-free queues should improve scaling.

---

### H2 — Allocation Pressure

Current confidence: Proven

Allocation pressure materially reduces throughput.

Observed impact:

Approximately 6× throughput improvement when allocation overhead was removed.

---

### H3 — Benchmark Overhead

Current confidence: Supported

Metrics collection and latency tracking impose measurable overhead.

Observed impact:

Approximately 60% throughput improvement when instrumentation was disabled.

However, instrumentation is not responsible for the worker scaling curve.

---

## Additional Findings

During validation testing a correctness issue was discovered:

```text
panic: send on closed channel
```

This indicates a lifecycle management bug in the worker pool experiment where producers may continue publishing after queue shutdown.

This issue must be resolved before future scalability experiments are considered authoritative.

---

## Conclusions

The original conclusion:

> Four workers appear optimal.

is not supported by the evidence.

A stronger conclusion is:

> Allocation pressure and instrumentation overhead significantly reduce absolute throughput, but removing both does not eliminate throughput degradation at higher worker counts. The remaining evidence strongly suggests synchronization contention within the current queue architecture is the dominant scalability constraint.

---

## Next Experiments

1. Fix channel lifecycle bug.
2. Validate queue contention directly.
3. Implement per-worker queue architecture.
4. Implement ring buffer queue architecture.
5. Implement lock-free queue architecture.
6. Compare synchronization costs across queue designs.

---

## Research Status

Allocation hypothesis: Validated.

Instrumentation hypothesis: Supported.

Queue contention hypothesis: Leading explanation.

Root cause investigation continues.
