# ADR-0002: Laboratory-First Philosophy

**Status:** Accepted

## Context

Engineering projects frequently accumulate dashboards, APIs, user management, deployment systems, and other product-oriented concerns. These additions increase complexity while contributing little to the project's primary objective: understanding event-processing systems.

## Decision

go-event-lab shall be treated as a laboratory rather than a product.

New functionality must satisfy at least one of the following criteria:

- Enables a new experiment.
- Improves measurement accuracy.
- Improves reproducibility.
- Improves analysis of experimental results.

Features that do not support these goals should be considered out of scope.

Examples of out-of-scope functionality include:

- User accounts
- Web dashboards
- Multi-tenant architectures
- Public APIs
- Authentication systems

## Consequences

Positive:

- Development effort remains focused on research.
- Scope creep is reduced.
- Experiments remain the primary artifact.

Negative:

- User experience may remain minimal.
- Certain conveniences may be intentionally omitted.

## Alternatives Considered

### Build a dashboard-first platform

Rejected because visualization can be added later without affecting experimental validity.
