# Notes for agents and contributors

## Decisions: read `docs/adr/` first

[`docs/adr/`](docs/adr/) holds the architecture decision records: why each
design decision was taken, the trade-offs accepted, the assumptions behind it,
and the proposals that were turned down. None of that can be read from the
code.

- Before you change a design, read the ADRs that touch it. A change that goes
  against an ADR with `status: accepted` is a revisit of that decision: say so,
  and supersede the ADR in the same change.
- Before you propose a feature, check for an ADR with `status: rejected`. It
  says why the idea lost.
- When a decision is taken that is hard to reverse, surprising without its
  context and the result of a real trade-off, add an ADR. The template and the
  rules are in [`docs/adr/README.md`](docs/adr/README.md).
- Never rewrite the decision of an existing ADR. Supersede it.

## Where the rest is

- How it works: read the code. Start at the package comments of `replay` and
  `internal/gen`.
- [`docs/ARCHITECTURE.md`](docs/ARCHITECTURE.md): the same as diagrams, for
  people. Change it only when a phase, a package or the order of a run changes.
- [`docs/DESIGN.md`](docs/DESIGN.md): why gonnect generates code, prior art, and
  the comparison with quint-connect. Single decisions are ADRs.
- [`docs/writing-specs.md`](docs/writing-specs.md): which specs the generator
  accepts, and the known gaps.
- [`examples/`](examples/): one example per feature.
- [`skills/`](skills/): agent skills for users of gonnect. They hold the
  workflow and point to the guide for the rules.
