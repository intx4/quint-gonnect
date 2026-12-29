---
status: superseded
date: 2026-12-27
superseded-by: generated-driver-interface-with-hand-fallback
---

# The user implements one generated driver interface

## Context

Three designs had been built side by side: a hand-written driver with a switch
over action names, a registry of handlers keyed by action name, and a
generator that emits a driver interface from the spec. The registry had the
cleanest runtime. The generated interface was the easiest to write a test
against. The stated criterion for the framework is that it be correct and easy
to use before it is elegant.

## Decision

The generator reads the spec and emits a driver interface with one method per
action and one method that reports the state. The user implements that
interface and calls one run function. The generator is always part of the
workflow. The registry stays as the runtime underneath; registering handlers by
hand through it is possible but unofficial and unsupported.

## Trade-offs accepted

- The generator is a second reader of the spec, next to quint. The two can
  disagree, which shows either as a wrong value delivered to the driver or as
  a spec that quint accepts and the generator refuses. See
  [fail-closed-generator](fail-closed-generator.md) for how that is contained.
- Specs that the generator cannot express have no supported path. Choreo-style
  specs, where all state sits in one library-owned variable, are in that group
  and were left out of the first release on purpose.
- A change of the spec changes the interface, so the driver stops compiling
  until it follows. This is wanted.

## Assumptions

- Users accept a code generation step, as they do for mocks.
- The shapes of spec that the generator refuses are rare enough, or easy
  enough to rewrite, that the refusals do not drive users away.

## Alternatives considered

- A hand-written driver with a switch over action names. Nothing is generated,
  but every mistake in a name or a type shows only at run time.
- Handler registry alone. Elegant, and immune to nothing that the generator is
  not also immune to, since the lost information is lost in quint's trace
  format. Only a generator can refuse such specs before a test runs.
