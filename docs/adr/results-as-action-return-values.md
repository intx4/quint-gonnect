---
status: rejected
date: 2026-12-28
---

# Let driver methods return the result that the spec records

## Context

Some specs record what the caller got back in a state variable. The driver
then has to remember the last result and report it as state, which is
bookkeeping in the driver and not a reading of the real system.

## Proposal

Let the user name that variable to the generator. Every action method then
returns a value of its type, gonnect compares it with the spec, and the
variable leaves the reported state.

## Why it was rejected

It helps only specs that keep such a history variable, a form gonnect cannot
require and that many Quint authors never use. The same information can be
modelled without it: a refused call becomes an action of its own with a guard,
and its driver method asserts the refusal. That needs no feature. The proposal
also forced every action to return a value, including those with nothing to
return.
