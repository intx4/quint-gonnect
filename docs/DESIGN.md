# Why gonnect generates a driver interface

gonnect reads a Quint spec and generates a Go interface that your test implements. The projects described below do not: with them, you write the names of the spec's actions into your test yourself. This page says why gonnect differs, what the difference costs, and what to do when it gets in the way.

For how gonnect works, see [the diagrams](ARCHITECTURE.md). Single decisions, with their trade-offs, are in [`adr/`](adr/README.md).

## Prior art

All of these projects replay traces of a Quint spec against real code. Statements about a project come from its source or documents, as read in December 2026.

**[quint-connect](https://github.com/quint-co/quint-connect)** (Rust) is the project that gonnect follows. It asks quint for traces, passes each step to a driver, and compares the state of the driver with the state of the spec after every step. The driver has one `step` method. Inside it, the `switch!` macro matches the action name and decodes the picks:

```rust
switch!(step {
    init => self.init(),
    MyAction(param1, param2?) => self.my_action(param1, param2)
})
```

The names `MyAction` and `param1` are written by hand. The macro turns them into strings and compares them with the trace when the test runs. It never reads the spec.

**[quint-connect-go](https://github.com/senna-lang/quint-connect-go)** (Go) gives a driver the action name as a string and the picks as a map of untyped values. The driver returns the variables to compare as a map too. The project tests itself against the Rust original on shared traces.

**[interchain-security](https://github.com/cosmos/interchain-security/tree/main/tests/mbt)** (Go) is a blockchain project and not a library. Its test reads trace files that a script generated earlier, and has a `switch` over action names written for this one spec. To get interesting traces, it asks quint to violate properties such as "no consumer can ever time out". gonnect reaches such states with [declared observations](adr/observations-declared-in-the-spec.md).

**[gotogether](https://github.com/chucklehead-dev/gotogether)** (Go) has a capability named `connect`, a Go counterpart of quint-connect. It dispatches by hand: a `Switch` map stands in for the macro, `Pick[T]` decodes a pick into a Go type, and each trace gets a new driver. The main weight of the project is the opposite direction, which checks traces recorded from a running program against the model. gonnect leaves that direction out, for [the reasons below](#scope-model-based-testing-not-trace-validation). This paragraph rests on gotogether's design document as read on 2026-12-29, not on its code.

## Scope: model-based testing, not trace validation

There are two directions in which to hold code to a spec:

- **From the spec to the code** is model-based testing: the spec produces behaviours, and a test makes the code follow them. gonnect does this. It replays traces of the spec against the code.
- **From the code to the spec** is trace validation, also called model-based trace-checking: the running program records what it did, and the spec judges the record. [Cirstea, Kuppe, Loillier and Merz](https://arxiv.org/abs/2404.16075) do this for TLA+, [PObserve](https://p-org.github.io/P/advanced/pobserve/pobserve) for P, and gotogether for Go and Quint.

gonnect does the first direction only. Replay has these advantages:

- **It adds nothing to production code.** The driver and the test live in test files. The code under test, its build and its telemetry stay as they are.
- **It runs in `go test`.** There is no recording to collect and no mapping from logs to the model to maintain and trust.
- **The spec chooses the behaviours.** Traces reach the states that the spec declares as important, also rare ones that a running system seldom shows.
- **A failure can be repeated.** It names a step, and the seed or the saved trace gives the same run again.

**What gonnect gives up.** Replay exercises only the behaviour that a driver can bring about in a test, and the driver has to control every decision of the code. It says nothing about what the deployed system does in production, about timing, or about real concurrency and failures that the test does not reproduce. Trace validation covers exactly that. The two directions complement each other, and a project can use both. Engineers at MongoDB describe their experience with both in [eXtreme Modelling in Practice](https://arxiv.org/abs/2006.00915) (VLDB 2020) and in [a follow-up from 2025](https://www.mongodb.com/company/blog/engineering/conformance-checking-at-mongodb-testing-our-code-matches-our-tla-specs).

[The ADR](adr/replay-spec-traces-against-the-implementation.md) records the decision.

## Two options for Go

A trace names an action and its picks. Something has to turn them into a call of your code. There are two ways:

| | Dispatch by hand | Generated typed interface |
|---|---|---|
| You write | Action names, pick names, a state type, and the calls | The methods of an interface, and the calls |
| You notice a changed spec | When a trace reaches the change | In most cases when you compile. A stale generated file fails the test at the start |
| Accepted specs | Every spec whose traces you can decode | Only specs that the generator understands |
| Lost information in a trace | Your code gets what the trace has, right or wrong | The generator refuses the spec |
| Extra build step | None | `go generate` after each change of the spec |

## Why gonnect generates code

**The compiler checks the driver against the spec.** Add an action to the spec, and the driver lacks a method. Change the type of a parameter, and the signature is wrong. Both stop the build and name the method. With dispatch by hand, a wrong name is a string that nothing checks until a trace contains the action.

Some changes still compile, such as two parameters of one Go type that change places. Type aliases in the spec prevent that case, because each alias becomes a Go type of its own. [Picks of one type arrive in a struct](adr/same-type-picks-arrive-in-a-struct.md) for the same reason.

**The generator can find lost information before a test runs.** Quint records picks, but not arguments. If a step computes an argument, or picks two values under one name, the trace does not hold what the driver needs. Code that sees only the trace cannot tell that a value is missing. The generator reads the spec, so it can, and it [refuses instead of guessing](adr/fail-closed-generator.md). It can also give each method [the parameters of its action](adr/method-arguments-from-action-parameters.md), and not the names that the step happened to use.

**The spec stays the only list.** The generator copies the state variables and the observations from the spec. A variable that you add to the spec is compared from then on, unless you leave it out by name. That matters because [the comparison of states is the only link](adr/state-equality-is-the-only-bridge.md) between the invariants of the spec and your code.

We think that the first reason alone justifies the build step. Go programmers already generate mocks this way.

## What it costs

- **It refuses some correct specs.** The generator has to follow the spec without running it. It does not evaluate conditions, so it also refuses specs that would replay correctly. In most cases the cure is a small rewrite, and [the guide](writing-specs.md) lists the cures. Specs built on the Choreo library have none.
- **Generated files can go stale.** You commit them, and you generate again after every edit of the spec, even of a comment. A test with a stale file fails and says so.
- **It depends on output that quint does not document.** The generator reads [the output of quint's type checker](adr/read-the-type-checker-output.md), an internal format. The run depends on how quint names actions, picks and variables in a trace, as dispatch by hand does too. gonnect therefore states which versions of quint it supports. With another version it [warns and goes on](adr/unsupported-quint-warns-and-never-blocks.md), and `gonnect-smoke` checks the installed quint against each assumption.
- **The generator is a second reader of the spec.** If it reads a spec differently from quint, the test is wrong. The tests of gonnect compare its reading with real traces to contain that.

## The way around: register actions by hand

The generated code only fills a table that maps action names to handlers. The run reads the traces and the table, and never the spec. So gonnect lets you fill the table yourself, with one `On` call for each action. That is dispatch by hand, on the same decoder, comparison and saved traces. The guide describes [how to do it](writing-specs.md#fallback-register-the-actions-by-hand).

It accepts a spec that the generator refuses, and it needs no build step. It loses what the generator gives:

- Nothing checks action names, pick names and types before a trace reaches them.
- Nothing refuses a spec whose traces lack a value. You have to know that your traces hold what your driver reads.
- You name the observations yourself, or the run does not look for them.
- Nothing checks that an invariant reads only variables that you compare.
- A change in an imported spec file does not make `go test` run again by itself.

This is why it is [the fallback and not a second default](adr/generated-driver-interface-with-hand-fallback.md). One idea for later is a check that compares a hand-written table with the spec, which would give part of the static checking back.

Nobody has tried the fallback on a Choreo spec yet.

## Comparison with quint-connect

The idea is the same. These differences are deliberate. The quint-connect column describes its source at commit `3b9eab8` from November 2026.

| | quint-connect | gonnect |
|---|---|---|
| Contract with the spec | Names in `switch!`, checked when a trace reaches them | Generated interface, checked by the compiler. By hand as a fallback |
| Build step | None | `go generate` |
| Choreo specs | Supported, with a path to the state inside a variable | Refused by the generator |
| Driver | One for all traces, so `init` has to reset it | A new one for each trace |
| State check | `State = ()` turns it off | Always on. Leaving out a variable needs `-skip`, and is refused if an invariant or an observation reads it |
| Difference in a failure message | Shown with `QUINT_VERBOSE=1` or higher | Always shown, with the steps that led to it |
| Failing trace | Reproduced from its seed | Also [saved in the source tree](adr/save-failing-traces-by-default.md), and replayed first next time |
| Action that no trace reached | Not reported | Fails the test, unless an option allows it |
| Observations of the spec | Not used | [Each one must be reached](adr/observations-declared-in-the-spec.md) |
| Violated invariant of the spec | An error from quint ends the test (inferred from the code, not run) | [Reported as a fault of the spec](adr/report-spec-faults-but-do-not-hunt-for-them.md), and the replay goes on |
| Version of quint | Not checked | Warning if not supported, and a smoke test |

Neither tool adds anything to production code: the driver lives with the tests.

quint-connect is the simpler tool, and it accepts more specs. gonnect trades that for errors that arrive earlier.
