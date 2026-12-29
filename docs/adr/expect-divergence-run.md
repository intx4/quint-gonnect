---
status: rejected
date: 2026-12-28
---

# A run that passes only if the replay fails

## Context

The only proof that a driver can see a kind of bug is to run a known-bad
implementation and require the replay to fail. Go cannot turn a failed test
into a passed one, so the lock example does this by running the test binary a
second time and reading its output.

## Proposal

Offer that as one generated call: it runs the replay in a child process and
passes if the replay fails with the expected messages.

## Why it was rejected

Someone has to write the bad implementation, and that can only be the user.
Almost no project keeps one. The users who want this kind of proof are better
served by a mutation tool, which produces the bad implementations itself and
needs an ordinary failing test, not a special call. The feature would have
served the lock example and little else.
