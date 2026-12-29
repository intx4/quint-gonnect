---
status: accepted
date: 2026-12-29
---

# Picks of the same type arrive in a struct

## Context

An action without parameters gives its driver method the values that it picks.
Go compares method signatures by the types of the parameters, not by their
names. If two picks have the same type, a method that takes them in the wrong
order still compiles. So does an old method after the spec reorders or renames
the two. Only the replay could catch the mistake.

## Decision

If two picks of such an action have the same Go type, the method receives one
generated struct with a field for each pick. Otherwise the picks are separate
parameters, in spec order.

A field has a name that the compiler checks. A new order of the picks in the
spec does no harm, and a renamed pick stops the driver compiling.

## Trade-offs accepted

- There are two forms of method, and one more pick can move an action from one
  form to the other. The driver stops compiling in that case, so the change is
  not silent.
- A driver can still read the wrong field. Only the replay can catch that.
- An action that already has a struct can gain a pick that the driver ignores,
  and the driver still compiles.

## Alternatives considered

- **A struct for every action with picks.** Picks of different types cannot be
  swapped without a compile error, and separate parameters are shorter to read.
- **One Go type for each pick, always.** It also catches swaps and renames, but
  drivers would need a conversion for each value. An author who wants this can
  declare a type alias in the spec.
- **Sort the picks by name.** A new order does no harm then, but a rename or a
  method with swapped parameters still compiles.
- **Compare the parameter names of the method with the spec.** It needs an
  analysis of the user's source, and it rejects harmless differences, such as a
  shorter name.
