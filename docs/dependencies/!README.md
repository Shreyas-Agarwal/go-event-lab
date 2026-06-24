# Dependency Adoption Records

## Purpose

go-event-lab follows a standard-library-first philosophy.

External dependencies are introduced only when they provide clear and measurable value beyond what can reasonably be achieved using the Go standard library.

This directory contains Dependency Adoption Records (DARs).

DARs provide historical context for dependency decisions and prevent future contributors from having to rediscover the rationale behind previous library selections.

---

## Relationship to ADRs

Architectural Decision Records (ADRs) answer:

> Why was a particular architectural strategy chosen?

Dependency Adoption Records answer:

> Why was a specific third-party library introduced?

Examples:

ADR:

```text
Use JSON for result persistence during Milestone 1.
```

DAR:

```text
Adopt DuckDB Go driver for analytical result storage.
```

---

## When a DAR Is Required

A DAR must be created whenever:

* A new third-party dependency is introduced.
* A major dependency is replaced.
* A dependency becomes foundational to the project.

DARs are not required for:

* Standard library packages.
* Tooling used exclusively outside runtime execution.
* Temporary experimentation branches.

---

## Naming Convention

```text
YYYY-MM-DD-dependency-name.md
```

Examples:

```text
2026-07-14-duckdb.md

2026-08-02-prometheus.md

2026-08-11-cobra.md
```

---

## Guiding Question

Every DAR should answer:

> Why was the standard library insufficient?

If that question cannot be answered clearly, the dependency should be reconsidered.
