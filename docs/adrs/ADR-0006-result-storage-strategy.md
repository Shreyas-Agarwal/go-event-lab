# ADR-0006: Result Storage Strategy

**Status:** Accepted

## Context

Experimental findings must be preserved for later analysis.

The project is expected to evolve rapidly during its early phases. Introducing analytical storage infrastructure too early risks increasing implementation complexity before benchmark validity has been established.

The project requires a storage approach that prioritizes simplicity while allowing future analytical workflows.

## Decision

Benchmark results shall initially be persisted as structured JSON documents.

Example:

```json
{
  "experiment": "worker-pool",
  "timestamp": "2026-06-24T20:00:00Z",
  "config": {
    "workers": 16,
    "payload_size": 1024
  },
  "results": {
    "throughput": 84231,
    "p95_latency_ms": 12
  }
}
```

JSON files shall be stored under:

```text
results/raw/
```

Future analytical storage systems may be introduced without changing experiment implementations.

DuckDB is the preferred analytical backend for future phases.

The expected evolution path is:

```text
Experiment
    ↓
JSON Result
    ↓
DuckDB Ingestion
    ↓
Analysis
```

Experiment execution must not depend on analytical storage infrastructure.

## Consequences

Positive:

- Early development remains simple.
- Storage concerns do not block experimentation.
- Results remain portable and human-readable.

Negative:

- Cross-experiment analysis will initially be manual.
- Querying large result sets may become cumbersome.

## Alternatives Considered

### Introduce DuckDB immediately

Rejected because persistence is not part of the initial research objective and would increase implementation complexity.

### Use PostgreSQL

Rejected because transactional guarantees are not required for benchmark result storage.

### Store results in memory only

Rejected because experimental findings must survive individual benchmark executions.
