# ADR-0001: Project Vision and Scope

**Status:** Accepted

## Context

Go is frequently taught through REST APIs, CRUD applications, and microservices. While these projects are valuable, they do not emphasize the characteristics that make Go particularly effective for systems engineering workloads, including concurrency, throughput optimization, event processing, and resource efficiency.

The purpose of go-event-lab is to provide a controlled environment for studying event-driven architectures through repeatable experiments.

## Decision

go-event-lab shall be developed as a systems research laboratory focused on understanding the behavior of event-processing architectures under varying workloads and constraints.

The project will prioritize experimentation, measurement, and reproducibility over feature development.

The primary outputs of the project are:

- Benchmark results
- Research notes
- Architectural findings
- Reproducible experiments

The project is not intended to become a production service, framework, or reusable platform.

## Consequences

Positive:

- Architectural decisions remain focused on experimentation.
- Benchmark results are easier to interpret and reproduce.
- Project scope remains manageable.

Negative:

- Certain production concerns may be intentionally ignored.
- Some implementation choices may prioritize observability over feature completeness.

## Alternatives Considered

### Build a production-grade event processing framework

Rejected because framework development introduces requirements unrelated to the project's research objectives.

### Build a SaaS application

Rejected because application requirements would dominate experimentation goals.
