# Roadmap

## Overview

The roadmap is organized around experiments rather than features.

Each phase introduces a new question about event-processing systems and provides the infrastructure necessary to answer that question.

---

# Phase 1 — Foundations

## Objective

Establish a minimal event-processing pipeline and benchmark framework.

## Deliverables

- Event envelope
- Generator interface
- Processor interface
- Benchmark runner
- Metrics collection
- JSON result persistence

## Questions

- Can experiments be executed reproducibly?
- Can benchmark results be collected consistently?

---

# Phase 2 — Worker Pool Scaling

## Objective

Understand how throughput changes as worker count increases.

## Experiments

Worker Counts:

```text
1
2
4
8
16
32
64
```

## Questions

- How does throughput scale?
- When does scaling plateau?
- What is the optimal worker count?

---

# Phase 3 — Queue Capacity

## Objective

Study the impact of buffering.

## Experiments

Queue Capacities:

```text
0
100
1000
10000
100000
```

## Questions

- How much buffering is useful?
- What are the memory tradeoffs?
- How does latency change?

---

# Phase 4 — Backpressure

## Objective

Understand overload behavior.

## Experiments

Producer throughput exceeds consumer throughput.

## Questions

- How does queue depth evolve?
- How quickly does memory increase?
- What signals indicate collapse?

---

# Phase 5 — Batching

## Objective

Measure batching tradeoffs.

## Experiments

Batch Sizes:

```text
1
10
100
1000
```

## Questions

- What throughput gains occur?
- What latency costs occur?
- What batch size is optimal?

---

# Phase 6 — Alternative Queue Architectures

## Objective

Compare queue implementations.

## Candidates

- Buffered Channels
- Ring Buffers
- Lock-Free Queues
- Custom Queues

## Questions

- Which implementation performs best?
- What complexity tradeoffs exist?

---

# Phase 7 — Failure Injection

## Objective

Introduce controlled instability.

## Scenarios

- Slow consumers
- Consumer crashes
- Processing pauses
- Burst workloads

## Questions

- How resilient is the system?
- Which metrics predict failure?

---

# Phase 8 — Observability

## Objective

Expose internal system behavior.

## Candidates

- Prometheus
- pprof
- OpenTelemetry

## Questions

- Which metrics are most useful?
- What overhead does observability introduce?

---

# Phase 9 — Analytical Storage

## Objective

Enable historical analysis of benchmark results.

## Candidates

- DuckDB

## Questions

- How do results evolve over time?
- Can benchmark runs be compared automatically?

---

# Phase 10 — Publications

## Objective

Convert findings into reusable knowledge.

## Deliverables

- Research notes
- Technical articles
- Benchmark reports
- Portfolio artifacts

The final output of go-event-lab is not software.

The final output is understanding.
