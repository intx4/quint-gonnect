---
status: accepted
date: 2026-12-27
---

# Report a fault of the spec loudly, but do not go looking for one

## Context

Quint checks the invariants of a spec while it generates traces. A violated
invariant means the spec is wrong, and a correct spec is the precondition for
everything else. Two questions followed. What to do with the traces when the
spec violates its own invariant. Whether to generate new traces when a saved
trace already fails.

## Decision

- A violated invariant fails the test with a message that names it as a fault
  of the spec. The traces are still replayed, so a failure of the
  implementation is reported in the same run.
- If a saved trace fails, the run ends there. No new traces are generated.

## Trade-offs accepted

A run that stops at a failing saved trace may leave a spec fault undiscovered
until that trace passes again. Gonnect is a refinement tool, not a model
checker; finding faults of the spec is quint's job.

## Assumptions

Users run quint on their spec on its own, and treat a spec fault reported by
gonnect as a side effect of normal operation, not as its purpose.
