---
status: accepted
date: 2026-12-29
---

# The generator reads the type checker output of quint, not its compiled output

## Context

The generator has to know which name each state variable and action has in a
trace. Quint has two machine-readable forms of a spec. The type checker writes
the modules as the author wrote them, with a table that resolves each name. The
compiler writes one flat module, with every import already resolved. The flat
form looks easier to read.

Experiments with quint 0.35.0 showed that the flat form has other names than
the traces. A variable of a module that is imported under another name keeps
that other name in the flat form, while the trace uses the original name.

## Decision

The generator reads the output of the type checker. It works out the names in
traces itself, from the import and the namespaces that the output records for
each use of a name. The simulator builds the names from the same information.

## Trade-offs accepted

- The generator has to follow imports and instances itself. That is a copy of a
  rule inside quint, and the two can disagree.
- The output of the type checker is an internal format of quint. It can change
  without notice.

## Assumptions

- Tests compare the names that the generator works out with real traces, for
  each kind of import.
- The compiled output keeps names that differ from the traces. If quint makes
  them the same, revisit this decision.

## Alternatives considered

- **Read the compiled output.** Besides the names, it loses what the generated
  code needs. It replaces type aliases by their definitions, it renames
  parameters, and it gives the copied definitions of an instance new
  identifiers, so they no longer match the other outputs of quint.
