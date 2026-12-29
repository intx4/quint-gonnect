---
status: accepted
date: 2026-12-27
---

# The lock example keeps the buggy lock, and a saved trace that catches it

## Context

The lock example is a copy of a real distributed lock on a document database.
Writing the spec exposed a real bug: a process whose lease expired could
release the lock of the process that took over.

## Decision

The example ships both the buggy and the fixed lock. One test shows that the
fixed lock refines the spec. Another shows that the replay of the buggy lock
fails, using a committed saved trace. Expiry is lazy: an expired lease is
replaced by the next acquisition, with no background cleanup and no database
feature for expiry, so that time is fully under the test's control.

## Trade-offs accepted

- The example contains code that is wrong on purpose, which a reader could
  copy. It is named and documented as buggy.
- The test that expects a failure has to run the test binary a second time,
  because Go cannot turn a failed test into a passed one. See
  [expect-divergence-run](expect-divergence-run.md).

## Assumptions

A framework that claims to find bugs is more convincing with a real one that
it found than with a clean example.
