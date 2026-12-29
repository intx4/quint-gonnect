---
status: accepted
date: 2026-12-29
supersedes: generated-driver-interface
---

# The user implements one generated driver interface, and may register actions by hand as a fallback

## Context

The earlier decision made the generated driver interface the only supported
way to write a test, and called registration by hand unofficial. Since then
the list of specs that the generator refuses has become concrete: some shapes
that quint accepts and that would replay correctly are refused, and a user who
cannot rewrite the spec has no way forward. The handler registry under the
generated code can already replay any trace whose values it can decode,
because it reads only the trace and never the spec.

The Rust original has only this second way: a hand-written mapping from action
names to calls, checked at run time.

## Decision

The generated driver interface stays the default and the recommended way. The
documentation, the examples and the error messages are written for it first.

Registering the actions by hand on the handler registry is a supported
fallback. It is documented, it has an example that is tested, and it has a
small constructor so that a test does not have to fill in what the generator
would. It is all or nothing for one spec: a test uses the generated package or
registers every action by hand. Mixing the two is not offered.

## Trade-offs accepted

- The fallback has no contract with the spec at compile time. A wrong action
  name, a wrong pick name or a missing action shows only when a trace reaches
  it. This is the weakness that the generated interface was chosen to remove,
  and it is why the fallback is not the default.
- The fallback does not get what the generator learns from the spec: the check
  that a skipped variable is not read by an invariant or an observation, the
  list of observations, and the detection of a change in an imported file.
- The registry is now a public surface that has to stay compatible. Before, it
  could change with the generator.
- Two ways to write a test have to be explained, and a reader has to be told
  which one to pick.

## Assumptions

- Most users never need the fallback. If most of them do, the generator
  refuses too much, and that is the thing to fix.
- A user who takes the fallback accepts run-time errors for it, as users of
  the Rust original do.

## Alternatives considered

- Keep the registry unofficial. A user whose spec is refused then depends on
  an interface that may change without notice, or cannot use gonnect.
- A mixed mode, with generated handlers and a few written by hand. It needs
  the generator to emit code for a spec that it partly refuses, which weakens
  its rule to refuse rather than guess. Left out until someone needs it.
