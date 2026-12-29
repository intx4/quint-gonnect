---
status: accepted
date: 2026-12-28
---

# The implementation is held to the spec only through state equality

## Context

A spec carries invariants and observations. The question was whether gonnect
should evaluate them on the implementation.

## Decision

Gonnect never evaluates an invariant or an observation on the implementation.
Quint evaluates them on the state of the spec. The implementation is held to
them because its state is found equal to the state of the spec after every
step. An implementation that breaks an invariant must first be in a state the
spec does not reach, so the replay fails there, usually one step before the
invariant itself would break. The failure is reported as diverging states, not
as a broken invariant.

Because this argument is the only bridge, anything that weakens the comparison
weakens every invariant silently. So a state variable that is left out of the
comparison may not be read by an invariant or an observation; such a spec is
refused.

## Trade-offs accepted

- Failure messages name the differing variable, not the property that would
  have been broken.
- A driver that reports less than the real state passes where it should fail,
  and gonnect cannot notice. See
  [mutation-testing-for-driver-blind-spots](mutation-testing-for-driver-blind-spots.md).

## Assumptions

Evaluating an invariant on the implementation would need the invariant in Go,
by translation or by hand. With a full comparison it would be redundant, and
with a lossy one it would look at the same lossy state.
