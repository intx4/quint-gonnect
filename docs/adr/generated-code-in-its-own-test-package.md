---
status: accepted
date: 2026-12-27
---

# Generated code lives in its own package, named after the spec

## Context

At first the generated file sat beside the test, in the test's package. Two
specs in one directory then collided on type names, and generated names mixed
with the user's own.

## Decision

Each spec gets a package directory of its own, named after the spec with the
suffix that Go uses for test helper packages, and one generated file in it.
This mirrors how mock generators place their output. Both names can be
overridden.

## Trade-offs accepted

Driver code has to qualify every generated type with the package name, which
makes it wordier.

## Assumptions

Users know the convention from mock generators and expect generated code to be
kept apart from code they edit.
