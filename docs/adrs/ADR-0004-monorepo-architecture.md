# ADR-0004: Monorepo Architecture

**Status:** Accepted

## Context

go-event-lab will contain multiple concerns:

- Experiment definitions
- Event generators
- Queue implementations
- Benchmark execution
- Metrics collection
- Result persistence
- Research artifacts

These components share common abstractions and evolve together.

A multi-repository approach would introduce unnecessary coordination overhead and duplicate infrastructure.

## Decision

go-event-lab shall be implemented as a single repository.

The repository shall contain:

- Core framework components
- Experiment implementations
- Generator implementations
- Documentation
- Research findings

The repository structure shall separate reusable framework code from experiment-specific code.

High-level structure:

```text
cmd/
internal/
experiments/
generators/
docs/
```

Framework code shall reside under `internal/`.

Experiment implementations shall reside under `experiments/`.

Research findings shall reside under `docs/research/`.

## Consequences

Positive:

- Shared abstractions remain centralized.
- Refactoring is simplified.
- Documentation remains colocated with implementation.
- Experiment reproducibility is improved.

Negative:

- Repository size will grow over time.
- Repository history may contain heterogeneous changes.

## Alternatives Considered

### Multiple repositories

Rejected because experiments, generators, and benchmarking infrastructure are tightly coupled and are expected to evolve together.

### Monolithic package structure

Rejected because it encourages mixing experimental code with framework code and reduces architectural clarity.
