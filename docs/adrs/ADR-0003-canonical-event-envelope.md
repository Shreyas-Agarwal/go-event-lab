# ADR-0003: Canonical Event Envelope

**Status:** Accepted

## Context

Experiments require a consistent unit of work that can be generated, queued, processed, and measured across multiple architectural configurations.

Without a common event representation, experimental results become difficult to compare.

## Decision

All workloads within go-event-lab shall operate on a canonical event envelope.

Initial implementation:

```go
type Event struct {
    ID        string
    Timestamp time.Time
    Type      string
    Payload   []byte
}
```

The event envelope represents the transport mechanism used throughout the system.

Individual generators may define domain-specific payloads, but all events must be wrapped within the canonical envelope.

The envelope definition may evolve over time while preserving the concept of a shared transport abstraction.

## Consequences

Positive:

- Experiments share a common unit of work.
- Generators become interchangeable.
- Benchmark comparisons become simpler.

Negative:

- Certain domain-specific optimizations may be hidden by abstraction.

## Alternatives Considered

### Generator-specific event structures

Rejected because comparisons across experiments become significantly more difficult.
