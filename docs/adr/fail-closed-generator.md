---
status: accepted
date: 2026-12-27
---

# The generator refuses what it cannot deliver exactly

## Context

A trace records the values of the state variables, one action name, and the
nondeterministic picks, one per name. It does not record arguments, results or
which calls happened. So some specs lose information on the way to the driver:
an argument that is computed and not picked, two picks with one name of which
quint keeps one, two named actions in one step. A framework that guesses in
those cases hands the driver a wrong value, and the failure is then blamed on
the implementation.

## Decision

When the trace cannot give the driver exactly what the spec meant, generation
fails with the location in the spec and the cure. The generator never guesses
and never falls back to a default. The same rule holds for checks that would
silently prove nothing: a skipped variable that an invariant or observation
reads, and a variable that an action leaves without a value.

## Trade-offs accepted

The generator does not evaluate conditions, so it also refuses some specs that
would in fact have been fine, for example same-named picks in branches that can
never be taken together. The user then has to rename a pick or split an action.
Over-rejection with a clear message was judged better than one silent wrong
delivery.

## Assumptions

- A rewrite of the spec that satisfies the generator is always small.
- The list of refused shapes is kept, with a cure for each, in the guide on
  writing specs. A refusal without a documented cure is a bug.
