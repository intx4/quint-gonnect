---
status: accepted
date: 2026-12-24
---

# Check an implementation by replaying traces of the spec against it

## Context

The goal is a Go counterpart of quint-connect: a way to keep a Quint spec and
real Go code in step. Three families of technique exist. Replaying traces that
the spec's simulator produces against the implementation. Recording what the
implementation did and asking the spec whether that behaviour is allowed.
Checking recorded histories of concurrent clients for consistency.

## Decision

Gonnect does only the first: quint generates traces, a driver performs each
step on the real code, and the state of the implementation is compared with
the state of the spec after every step.

## Trade-offs accepted

- The test is only as good as the traces. Behaviour that no replayed trace
  reaches is not tested.
- Each step runs alone. Real concurrency, interleavings inside one call, and
  timing are out of reach.
- The implementation is seen only through what its driver reports as state.

## Assumptions

Quint keeps offering a simulator that writes traces with the action taken and
the nondeterministic picks of each step.

## Alternatives considered

- Validating implementation traces against the spec. A different project with
  different tooling; declared out of scope.
- History checking of concurrent clients. It answers a different question and
  needs no spec refinement; out of scope.
