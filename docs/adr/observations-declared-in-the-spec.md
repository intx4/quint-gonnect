---
status: accepted
date: 2026-12-28
---

# Each observation declared in the spec must be reached by a replayed trace

## Context

Random traces may never reach the interesting situations, such as a takeover
after an expired lease. The check for actions that were never taken does not
help, because such a situation is an outcome of an action and not an action.
Another Go project steers its traces by passing negated properties as
invariants and using the counterexamples. Quint can search for a trace that
reaches a declared observation directly.

## Decision

An observation declared in the spec is a requirement on every run: gonnect
asks quint for one trace that reaches it and replays that trace, beside the
random ones. If quint finds none within the search budget, the test fails as a
problem of the spec or of the options. Declaring the observation is the opt-in.
There is one switch to turn the search off, and a separate budget for it.

## Trade-offs accepted

- One trace per observation, and only up to the first state that satisfies it.
  A loosely worded observation can be reached without testing the case the
  author had in mind.
- A rare observation can fail a run by chance.
- The option that tolerates untaken actions does not tolerate unreached
  observations. Fewer combinations was preferred over flexibility.

## Assumptions

The spec is the single place where interesting situations are named. A list of
names in Go would drift from it.

## Alternatives considered

- A list of goals in the run options. Two places to keep in step.
- A way to skip single observations by name. It would let coverage disappear
  quietly.
- Negated invariants as selectors. A workaround for what quint now offers.
