---
status: accepted
date: 2026-12-27
---

# The core module has no third-party dependencies

## Context

Gonnect is a test dependency of other people's modules. The lock example needs
a database driver and a container library, and mutation testing needs a tool.

## Decision

The core module depends on the standard library only. An example that needs
anything else is a module of its own. Tools are run by pinned version from the
command line and never enter a module file.

## Trade-offs accepted

The core carries its own small implementations of things a library would give,
such as decoding of trace files and state comparison with readable diffs.

## Assumptions

The trace format is small and stable enough that owning its decoder costs less
than a dependency would cost every user.
