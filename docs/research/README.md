# Research Notes

## Purpose

go-event-lab is a laboratory for studying event-processing systems.

The primary output of the project is not code.

The primary output of the project is knowledge.

Research notes capture the findings, observations, hypotheses, and conclusions produced by experiments conducted within the laboratory.

These notes serve as the bridge between benchmark execution and architectural understanding.

---

## Philosophy

Every experiment should answer a question.

Examples:

- How does throughput change as worker count increases?
- How much buffering is enough?
- When does backpressure become collapse?
- What is the cost of batching?
- When do additional workers stop helping?

The goal is not to collect benchmark numbers.

The goal is to explain why those numbers occur.

---

## Research Process

Each experiment follows the same process:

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

The research note is the permanent record of that process.

---

## Research Note Structure

Every research note should be created from the experiment template.

Recommended naming convention:

```text
YYYY-MM-DD-topic.md
```

Examples:

```text
2026-06-24-worker-pool-scaling.md

2026-06-25-queue-capacity.md

2026-06-26-backpressure-collapse.md

2026-06-27-batching-costs.md
```

---

## Principles

### Record Surprises

Unexpected findings are often more valuable than expected findings.

If the results differ from the hypothesis, document why.

### Preserve Context

A benchmark result without configuration is not useful.

Always record:

- Experiment configuration
- Environment
- Hardware assumptions
- Measurement duration

### Separate Observation From Interpretation

Observation:

> Throughput stopped increasing after 16 workers.

Interpretation:

> Scheduler overhead likely exceeded the benefit of additional concurrency.

These are different statements and should be recorded separately.

### Document Failures

Failed experiments are valid results.

An experiment that disproves a hypothesis is often more informative than one that confirms it.

---

## Expected Outcomes

Research notes may eventually become:

- Technical blog posts
- LinkedIn articles
- Conference talks
- Interview discussion material
- Design references for future projects

Research notes should therefore prioritize clarity and reproducibility over brevity.

---

## Future Integration

Future versions of go-event-lab may automatically generate portions of research notes from benchmark results.

However, interpretation and conclusions will remain human responsibilities.

The laboratory can measure systems.

Understanding them remains the goal.
