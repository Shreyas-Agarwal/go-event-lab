# Worker Pool Scaling — Initial Observation

Date: 2026-06-24

## Question

How does throughput scale with increasing worker count?

## Configuration

* Producer: SyntheticGenerator (unbounded)
* Queue Capacity: 10,000
* Payload Size: 1 KB
* Duration: 10s
* Warmup: 5s
* Iterations: 3

## Observation

Throughput increased from approximately 944k events/sec at 1 worker to approximately 1.00M events/sec at 4 workers.

Beyond 4 workers, throughput decreased significantly:

* 8 workers: ~701k/sec
* 16 workers: ~539k/sec
* 32 workers: ~354k/sec
* 64 workers: ~210k/sec

## Initial Hypotheses

1. Scheduler contention increases with worker count.
2. Channel contention dominates beyond four workers.
3. Benchmark instrumentation may introduce overhead.
4. Memory pressure and garbage collection contribute to degradation.

## Next Experiments

* Disable metric collection and compare results.
* Profile worker counts of 4 and 64 using pprof.
* Test alternative queue implementations.
* Measure channel operation overhead independently.
