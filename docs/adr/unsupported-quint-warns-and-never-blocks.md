---
status: accepted
date: 2026-12-29
---

# An unsupported quint gives a warning and never blocks; a smoke test lets the user check it

## Context

Gonnect depends on behaviour that quint does not document: which action name
and which picks a trace records, how imported variables are named, how values
are encoded, and the internal format of the type checker. All of it was
established by experiment with one version of quint. A later version can change
any of it, and some changes would hand a driver a wrong value without a
message. Nothing said which versions are supported. A difference was only
logged at run time.

Quint releases often, and most releases change nothing that matters here. A
user often cannot choose the version, because other tools need it too.

## Decision

One constraint, in one place, says which versions of quint are supported. It
lists only versions on which the assumptions were checked. With any other
version, the generator prints a warning and goes on, and a test run logs a
note. Neither fails because of the version.

A smoke test comes with the library. The user runs it against the installed
quint, and it checks each assumption separately. If all hold, the user can
ignore the warning. If one fails, the smoke test says which kind of spec is
affected, and the user decides whether to go on.

This differs on purpose from the rule that the generator refuses what it cannot
deliver exactly. That rule is about a spec that is known to lose information.
An unknown version is only a possible problem, and the user can check it.

## Trade-offs accepted

- A user can go on with a version that breaks an assumption which the smoke
  test does not cover. The test can then be wrong without a message.
- A user can ignore the warning and never run the smoke test.
- The smoke cases are a second list of assumptions beside the tests of the
  library. A new assumption has to be added to both.

## Assumptions

- The smoke test is fast and needs only quint and the Go toolchain, so that
  running it is easier than guessing.
- Someone runs it on each new version of quint, and widens the constraint.

## Alternatives considered

- **Refuse in the generator.** It would block every user on the day of a quint
  release, although most releases change nothing that matters.
- **Fail at run time on a different minor version.** Patch releases can change
  undocumented behaviour too, and a red test would blame the implementation
  for a version of a tool.
- **Test several versions in CI and nothing else.** It informs the maintainers,
  not a user whose version came out after the last release of gonnect.
