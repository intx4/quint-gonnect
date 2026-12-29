---
status: accepted
date: 2026-12-27
---

# A driver method takes the parameters of its action

## Context

The trace names the picks of a step, not the arguments of the action. An
earlier form of the generated interface handed each method the picks of the
step. Pick names are local to the step definition, so the same action called
from two places could arrive with different shapes, and a reader of the
interface could not tell what a method needed.

## Decision

A driver method has the parameters that the action declares in the spec, with
their types, including type aliases. The generator works out, from the call in
the step definition, which pick fills which parameter. If it cannot, generation
fails.

## Trade-offs accepted

An argument that is computed from state and not picked cannot be delivered,
because the trace does not hold it. Such a spec is refused, and the user turns
the computation into a pick or moves it into the action.

## Assumptions

Users write actions with parameters and pick the arguments in the step
definition, which is the common Quint style.
