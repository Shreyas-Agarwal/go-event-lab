# Milestone 1

## Goal

Deliver the first operational version of go-event-lab.

At the completion of this milestone, experiments should be executable, measurable, and reproducible.

---

## Included Scope

### Benchmark Framework

- Experiment lifecycle
- Experiment configuration
- Metrics collection
- Result persistence

### Event Model

- Canonical event envelope

### Workload Generation

- Synthetic event generator

### Experiments

#### Worker Pool Scaling

Measure:

- Throughput
- Latency
- Memory

#### Queue Capacity

Measure:

- Throughput
- Latency
- Memory

#### Backpressure

Measure:

- Queue growth
- Memory growth
- Latency growth

#### Batching

Measure:

- Throughput
- Latency
- CPU utilization

### Result Persistence

- JSON output
- Raw benchmark storage

### Research Workflow

- Research note template
- Experiment documentation

---

## Excluded Scope

The following items are intentionally excluded:

### Infrastructure

- Kubernetes
- Docker orchestration
- Cloud deployment

### Distributed Systems

- Kafka
- Redpanda
- NATS
- RabbitMQ

### User Interfaces

- Web dashboards
- React applications
- REST APIs

### Operational Concerns

- Authentication
- Authorization
- Multi-tenancy
- User accounts

### Advanced Observability

- Prometheus
- OpenTelemetry
- Grafana

These concerns may be evaluated in future milestones but are not required for Milestone 1.

---

## Success Criteria

Milestone 1 is complete when:

### Framework

- Experiments can be executed through a common framework.
- Experiment configuration is recorded.
- Results are persisted.

### Experiments

- Worker Pool experiment executes successfully.
- Queue Capacity experiment executes successfully.
- Backpressure experiment executes successfully.
- Batching experiment executes successfully.

### Research

- At least one completed research note exists for each experiment.

### Reproducibility

- Benchmark runs can be repeated with identical configuration.
- Results remain comparable across executions.

---

## Deliverables

Expected repository artifacts:

```text
docs/
adrs/
design/
research/

internal/
experiments/
generators/

results/raw/
```

Expected outputs:

```text
Benchmark Results
Research Notes
Experimental Findings
```

Milestone 1 is considered successful when the laboratory produces knowledge, not merely executable code.
