# ADR-0007: Dependency Philosophy

**Status:** Accepted

## Context

go-event-lab exists to study event-processing architectures, concurrency patterns, throughput, latency, and resource utilization.

The project is intended to serve as a controlled environment for experimentation and measurement.

Third-party dependencies provide value but also introduce:

* Additional complexity
* Additional maintenance burden
* Additional upgrade requirements
* Additional performance characteristics
* Additional abstraction layers

Unnecessary dependencies may obscure system behavior and complicate experimental interpretation.

The project therefore requires a deliberate approach to dependency adoption.

## Decision

go-event-lab shall adopt a standard-library-first philosophy.

The Go standard library should be preferred whenever it provides functionality that satisfies project requirements.

External dependencies must justify their inclusion through clear and measurable benefits.

Dependencies should be introduced only when they materially improve one or more of the following:

* Experimental capability
* Measurement accuracy
* Developer productivity
* Maintainability

Convenience alone is not sufficient justification.

## Initial Technology Strategy

The first implementation should prioritize:

```text id="3kgfsy"
context
flag
log/slog
runtime
runtime/pprof
sync
sync/atomic
testing
time
```

Milestone 1 should be achievable using predominantly standard library components.

## Examples

### Command-Line Parsing

Preferred:

```go id="j7llj7"
flag
```

Deferred:

```text id="2n0t6f"
cobra
urfave/cli
```

Rationale:

Milestone 1 requires only a small number of commands and flags.

The complexity introduced by a dedicated CLI framework is not currently justified.

---

### Logging

Preferred:

```go id="x8wkk9"
log/slog
```

Deferred:

```text id="cxhrhq"
zap
zerolog
logrus
```

Rationale:

The standard library provides structured logging capabilities sufficient for benchmark execution and analysis.

---

### Configuration

Preferred:

```go id="u2j7q9"
flag
encoding/json
```

Deferred:

```text id="1ghxoz"
viper
koanf
```

Rationale:

The project currently has limited configuration requirements.

---

### Dependency Injection

Preferred:

```go id="r7jjr6"
Constructor-based composition
```

Deferred:

```text id="i7zc6h"
wire
fx
dig
```

Rationale:

The codebase is currently small enough that explicit dependency wiring remains simpler and easier to understand.

## Consequences

Positive:

* Lower complexity.
* Faster onboarding.
* Smaller dependency graph.
* Easier performance analysis.
* Reduced maintenance burden.

Negative:

* Some features may require additional implementation effort.
* Certain conveniences may be deferred.

## Exceptions

A dependency may be introduced when:

1. The standard library does not provide equivalent functionality.
2. The dependency materially improves the project.
3. The dependency aligns with project goals.
4. The dependency's operational and maintenance costs are justified.

The rationale for significant dependencies should be documented.

## Dependency Adoption Records

All third-party dependencies introduced into the repository must be accompanied by a Dependency Adoption Record.

Dependency Adoption Records are stored under:

```text id="4l7t5j"
docs/dependencies/
```

Each record must include:

The purpose of these records is to document:

- Date of adoption
- Dependency name and version
- Problem being solved
- Standard library alternative considered
- Reason the standard library was insufficient
- Alternatives evaluated
- Expected benefits
- Expected risks
- Future reevaluation criteria

> Note that Dependency Adoption Records are not ADRs

ADRs describe architectural decisions

Dependency Adoption Records describe the adoption of specific external libraries within constraints.

## Alternatives Considered

### Dependency-First Development

Rejected because the project's purpose is to study systems behavior rather than maximize development convenience.

### No External Dependencies

Rejected because certain future capabilities, such as analytical storage and observability tooling, may justify external libraries.

## Future Work

Future ADRs may document the adoption of:

* DuckDB drivers
* Prometheus clients
* OpenTelemetry SDKs
* Alternative queue implementations

Each adoption should be evaluated individually against the principles defined in this ADR.
