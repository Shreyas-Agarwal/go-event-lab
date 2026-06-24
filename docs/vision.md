# Vision

## Overview

go-event-lab is a laboratory for studying event-processing systems in Go.

The project exists to explore the architectural decisions that influence throughput, latency, memory consumption, concurrency, and system behavior under load.

Rather than building applications, the project focuses on constructing controlled experiments that isolate specific system characteristics and make them measurable.

The objective is not to determine whether Go can process a large number of events.

The objective is to understand which architectural decisions enable or limit that capability.

---

## Motivation

Many Go learning resources focus on:

- REST APIs
- CRUD applications
- Microservices
- Web services

While valuable, these projects often underutilize the capabilities that make Go particularly effective for systems programming:

- Lightweight concurrency
- Event processing
- Worker pools
- Backpressure management
- Memory efficiency
- Throughput optimization

go-event-lab was created to study those characteristics directly.

---

## Core Questions

The project is centered around a series of recurring questions:

### Concurrency

- How well do worker pools scale?
- When do additional workers stop helping?
- What limits throughput?

### Queues

- How much buffering is enough?
- What is the cost of excessive buffering?
- How does queue depth influence latency?

### Backpressure

- What happens when producers outpace consumers?
- How quickly does instability emerge?
- Which metrics provide early warning signals?

### Batching

- What is the throughput benefit of batching?
- What latency penalty does batching introduce?

### Resource Utilization

- How does memory usage evolve under load?
- What role does garbage collection play in throughput?

---

## Principles

### Experimentation Over Features

Experiments are the primary artifact.

Features only exist to support experimentation.

### Measurement Over Assumption

Architectural decisions should be informed by benchmark results whenever possible.

### Reproducibility Over Convenience

Experiments should be repeatable and comparable across time.

### Simplicity Before Complexity

Additional infrastructure should only be introduced when it directly supports research goals.

---

## Expected Outcomes

The project aims to produce:

- Benchmark data
- Research notes
- Architectural findings
- Technical articles
- Reusable systems knowledge

The ultimate goal is a deeper understanding of event-driven systems and their behavior under varying conditions.

---

## Relationship to Transit Intelligence

Transit Intelligence studies the behavior of transit networks.

go-event-lab studies the behavior of event-processing systems.

Both projects share a common theme:

Understanding how complex systems behave under changing conditions and constraints.

Findings from go-event-lab may inform future architectural decisions within Transit Intelligence.
