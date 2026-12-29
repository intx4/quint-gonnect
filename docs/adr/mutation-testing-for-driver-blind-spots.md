---
status: accepted
date: 2026-12-28
---

# Recommend mutation testing to find what a driver cannot see

## Context

A green replay says that the implementation equals the spec on what the driver
reports, along the traces that were replayed. A driver that reports less than
the real state, or traces that never reach a behaviour, let a wrong
implementation pass. Gonnect cannot detect either, since the driver and the
traces are all it has.

## Decision

Gonnect adds no feature for this. The documentation recommends running a
mutation testing tool against the replay test, and one example shows it with
real output: with an honest driver every mutant is killed, and with a driver
that hides one variable a mutant of that variable survives.

## Trade-offs accepted

- It is advice, not enforcement. A user who does not run the tool learns
  nothing about their driver.
- Mutation tools make small changes only. A surviving mutant is a finding; no
  surviving mutant is not a proof.

## Assumptions

- Users do not keep a deliberately broken implementation around, so a feature
  that needs one would serve almost nobody.
- A replay test is an ordinary Go test, so any mutation tool can run it
  without knowing gonnect.

## Alternatives considered

Two proposals were rejected:
[expect-divergence-run](expect-divergence-run.md) and
[results-as-action-return-values](results-as-action-return-values.md).
