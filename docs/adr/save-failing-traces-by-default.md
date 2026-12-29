---
status: accepted
date: 2026-12-27
---

# A failing trace is saved in the source tree and replayed first from then on

## Context

Traces are random. A divergence found once may not be found by the next run,
and a seed alone stops reproducing the trace when the spec or quint changes.

## Decision

A trace whose replay fails is written to a directory in the source tree, on by
default. Every later run replays the saved traces before it generates new
ones. The directory can be changed, and saving can be turned off.

## Trade-offs accepted

- A test run writes into the source tree. Tools that run the test many times
  on broken code, such as mutation testing, must turn saving off.
- A saved trace can stop fitting the spec after a change. It then fails with a
  message that says so, and someone has to delete or regenerate it.

## Assumptions

Users commit saved traces, as they commit a fuzzing corpus, so that a bug once
found stays covered.
