---
status: accepted
date: 2026-12-27
---

# A replay test fails when a dependency is missing; it never skips

## Context

The lock example needs a database in a container. The first version skipped
the test when no container runtime was available, which is the usual Go habit
for integration tests.

## Decision

A replay test never skips. A missing quint, a missing container runtime, a
stale generated file, or a driver that ends the test early are all failures.

## Trade-offs accepted

The test suite is red on a machine without the dependencies, including a
contributor's laptop. That is the intended signal.

## Assumptions

A refinement test that did not run is indistinguishable from one that passed
in most test output, and a skipped test is the easiest way for a spec and its
implementation to drift apart unnoticed.
