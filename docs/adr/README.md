# Architecture decision records

An ADR records why a decision was taken: the situation, the trade-offs that
were accepted, and the assumptions behind it. It holds what cannot be read
from the code. It does not explain how something works; that belongs in the
code, and as diagrams in [`docs/ARCHITECTURE.md`](../ARCHITECTURE.md).

## Rules

- One decision per file. The file name is the decision in a few kebab-case
  words and never changes. There are no sequence numbers; `date` gives the order.
- Write about the idea, not the code. Names of types, functions and files move
  in refactors that leave the decision untouched.
- Never rewrite the decision of an existing ADR. To change a decision, write a
  new ADR with `supersedes`, and set the old one to `status: superseded` with
  `superseded-by`. The old text stays.
- Write an ADR only for a decision that is hard to reverse, surprising without
  its context, and the result of a real trade-off. Record a rejected proposal
  when someone is likely to propose it again.

## Status

| Status | Meaning |
|---|---|
| `accepted` | Still valid; the code is expected to follow it |
| `superseded` | Replaced by the ADR named in `superseded-by` |
| `rejected` | A proposal that was considered and turned down |

## Template

```md
---
status: accepted
date: YYYY-MM-DD
---

# The decision, as a sentence

## Context

What forced a decision. What was true at the time.

## Decision

What was decided, in one or two paragraphs.

## Trade-offs accepted

What this costs, and why that cost was acceptable.

## Assumptions

What has to stay true for the decision to hold. If one of these breaks,
revisit the decision.

## Alternatives considered

Only the ones worth remembering, each with the reason it lost.
```

`date` is the day the decision was taken. Sections without content are left
out. A superseding ADR adds `supersedes: <file name without .md>` to its
header; the superseded one gets `superseded-by: <file name without .md>`.
