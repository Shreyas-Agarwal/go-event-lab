# go-event-lab

> A laboratory for exploring throughput, latency, concurrency, backpressure, and event-processing architectures in Go.

## Why This Exists

Many Go projects answer questions like:

- How do I build a REST API?
- How do I structure a microservice?
- How do I implement CRUD operations?

Those are useful skills.

They are not the questions that make Go interesting.

Go was designed for systems that must process large numbers of events efficiently under real-world constraints.

Questions such as:

- How well do worker pools scale?
- When does adding more concurrency stop helping?
- How much buffering is enough?
- What happens when producers outpace consumers?
- What is the real cost of batching?
- How do latency and throughput trade off against one another?

go-event-lab exists to answer those questions through controlled, repeatable experiments.

---

## Core Idea

Every experiment starts with a hypothesis.

Example:

> Throughput increases linearly with worker count until CPU resources become saturated.

The experiment is then executed, measured, documented, and analyzed.

The objective is not simply to collect benchmark numbers.

The objective is to understand why systems behave the way they do.

---

## Example Questions

### Worker Pools

At what point does adding more workers stop increasing throughput?

### Queue Capacity

How much buffering is enough?

### Backpressure

What happens when producers generate events faster than consumers can process them?

### Batching

How much throughput can be gained by processing events in groups?

What latency penalty is introduced?

### Resource Utilization

How do memory consumption and garbage collection influence system behavior under load?

---

## Conceptual Architecture

```text
Generator
    ↓
Queue
    ↓
Processor
    ↓
Metrics
    ↓
Results
```

Each component can be swapped, measured, and compared.

The objective is not to discover the "best" architecture.

The objective is to understand the tradeoffs.

---

## Experiments

### Worker Pool Scaling

Investigates how throughput changes as worker count increases.

```text
1 → 2 → 4 → 8 → 16 → 32 → 64 workers
```

Questions:

- Where does scaling plateau?
- What causes saturation?

---

### Queue Capacity

Investigates the impact of buffering.

```text
0 → 100 → 1,000 → 10,000 → 100,000
```

Questions:

- How much buffering is useful?
- What are the memory tradeoffs?

---

### Backpressure

Investigates overload behavior.

```text
Producer > Consumer
```

Questions:

- How does queue depth evolve?
- Which metrics predict collapse?

---

### Batching

Investigates amortization effects.

```text
1 → 10 → 100 → 1,000 events per batch
```

Questions:

- What throughput gains occur?
- What latency costs occur?

---

## Research Workflow

Every experiment follows the same process.

```text
Question
    ↓
Hypothesis
    ↓
Experiment
    ↓
Measurement
    ↓
Observation
    ↓
Conclusion
    ↓
New Questions
```

Research findings are documented under:

```text
docs/research/
```

---

## Repository Structure

```text
docs/
├── adrs/
├── design/
└── research/

experiments/
generators/
internal/

results/
```

Key documentation:

- Vision → `docs/vision.md`
- Roadmap → `docs/roadmap.md`
- Milestone 1 → `docs/milestone-1.md`
- ADRs → `docs/adrs/`
- Design Docs → `docs/design/`

---

## Current Status

Current milestone:

**Milestone 1 — Foundations**

In progress.

Goals:

- Benchmark framework
- Worker pool experiment
- Queue capacity experiment
- Backpressure experiment
- Batching experiment
- Research workflow

---

## Relationship to Transit Intelligence

This project originated as a companion to the Transit Intelligence research platform.

Transit Intelligence studies how transportation networks behave.

go-event-lab studies how event-processing systems behave.

Both projects are ultimately concerned with the same underlying question:

> How do complex systems respond to changing load, constraints, and failure conditions?

Insights from go-event-lab may inform future architectural decisions within Transit Intelligence.

---

## License

Licensed under the Apache License 2.0.

See LICENSE for details.
