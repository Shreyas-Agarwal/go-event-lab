# Contributing to go-event-lab

Thank you for your interest in contributing.

Before contributing, please read:

- docs/vision.md
- docs/roadmap.md
- docs/milestone-1.md
- docs/adrs/

Understanding the project's goals is more important than understanding its code.

---

# Project Philosophy

go-event-lab is a laboratory for studying event-processing systems.

The primary output of the project is:

- Knowledge
- Experimental findings
- Research notes

The primary output is not:

- Frameworks
- Products
- Dashboards
- APIs

Code exists to support experimentation.

Experiments exist to answer questions.

---

# Before Adding New Functionality

Contributors should ask:

1. Does this enable a new experiment?
2. Does this improve measurement quality?
3. Does this improve reproducibility?
4. Does this improve analysis?

If the answer to all four questions is "no", the change is likely out of scope.

---

# Documentation First

Architectural changes should be documented before implementation.

Required documents depend on the change:

| Change Type            | Required Documentation |
| ---------------------- | ---------------------- |
| Architectural Decision | ADR                    |
| New Experiment         | Design Document        |
| New Finding            | Research Note          |

Code should follow documentation whenever possible.

---

# Experiment Design

Experiments should begin with a question.

Examples:

- How does throughput scale with worker count?
- What is the effect of queue capacity?
- When does backpressure emerge?

Experiments should include:

- Hypothesis
- Configuration
- Metrics
- Results
- Conclusions

Benchmark numbers without interpretation are incomplete.

---

# Research Notes

Every significant experiment should produce a research note.

Research notes should document:

- Research question
- Hypothesis
- Methodology
- Results
- Interpretation
- Conclusions

Research artifacts are considered first-class project outputs.

---

# Coding Standards

General guidelines:

- Prefer standard library solutions.
- Minimize dependencies.
- Favor clarity over cleverness.
- Optimize only when measurement justifies it.

Benchmark-driven optimization is encouraged.

Assumption-driven optimization is discouraged.

---

# Pull Requests

Pull requests should:

- Describe the problem being solved.
- Explain why the change is needed.
- Reference relevant ADRs or design documents.
- Include benchmark evidence when performance claims are made.

Performance improvements without measurements may be rejected.

---

# Scope Boundaries

The following are currently out of scope:

- User accounts
- Authentication
- Web dashboards
- REST APIs
- Multi-tenancy
- Cloud deployment

See ADR-0002 for additional context.

---

# Final Principle

The purpose of go-event-lab is not to build software.

The purpose of go-event-lab is to understand systems.
