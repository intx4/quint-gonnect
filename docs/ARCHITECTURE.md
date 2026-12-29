# How gonnect works

gonnect checks Go code against a [Quint](https://quint-lang.org) spec. It asks quint for example runs of the spec, called traces, and performs each trace on your code. After every step it compares the state of your code with the state of the spec.

This page is the picture. For the reasons, read [why gonnect has this shape](DESIGN.md). For the rules that a spec has to follow, read [the guide](writing-specs.md). For the details, read the code.

The examples come from [`examples/bank`](../examples/bank), a bank account that refuses to go below zero.

## One spec, read twice

The spec is read when you generate code, and again when you run the test. Blue boxes are files that you write. Green boxes are files that gonnect writes.

```mermaid
flowchart LR
    spec["bank.qnt<br/>the spec"]:::yours
    impl["bank.go<br/>your code"]:::yours
    driver["bank_test.go<br/>your driver"]:::yours
    gen["gonnect-gen"]
    pkg["bankmbttest<br/>Driver, State, Run"]:::generated
    run["go test"]
    quint["quint simulator"]
    verdict["pass or fail"]

    subgraph generate["Generate time"]
        gen
    end
    subgraph test["Test time"]
        run
        quint
        verdict
    end

    spec --> gen --> pkg
    pkg -->|"implemented by"| driver
    driver -->|calls| impl
    driver --> run
    spec --> quint
    quint -->|traces| run
    run --> verdict

    classDef yours fill:#dbeafe,stroke:#1d4ed8,color:#111
    classDef generated fill:#dcfce7,stroke:#15803d,color:#111
```

The generated code remembers a hash of each spec file. If the spec changes and you do not generate again, the test fails before it replays anything.

## Generate time: from the spec to a Go package

`gonnect-gen` does not parse Quint itself. It reads what quint's own parser and type checker print, in `internal/gen`.

```mermaid
flowchart TD
    spec["Quint spec"] --> quint["quint parse<br/>quint typecheck"]
    quint -->|"modules, types,<br/>source positions"| load

    subgraph generator["gonnect-gen"]
        load["Load<br/>find the main module"]
        collect["Collect<br/>variables, actions,<br/>picks, observations"]
        check["Check<br/>is everything the driver<br/>needs in a trace?"]
        build["Build<br/>Go types and methods"]
        render["Render<br/>one Go file"]
        load --> collect --> check --> build --> render
    end

    check -->|no| refuse["Error with the place<br/>in the spec"]
    render --> pkg["Generated package"]
    pkg --> d["Driver<br/>one method per action"]
    pkg --> s["State<br/>one field per variable"]
    pkg --> r["Run<br/>and a handler table"]
```

An error in any phase stops the generator, and it writes no file.

You implement `Driver`. The handler table is internal: it connects the action names in traces to the methods of your driver.

## Test time: one trace from start to end

The package `replay` does the work of a test run. This is one new trace that passes or fails:

```mermaid
sequenceDiagram
    participant T as Your test
    participant R as Run (replay)
    participant Q as quint
    participant H as Handler table
    participant D as Your driver
    participant C as Your code

    T->>R: Run(newDriver, options)
    R->>Q: simulate the spec
    Q-->>R: trace files (ITF JSON)
    R->>H: look up and decode every step
    H-->>R: typed calls and spec states
    R->>D: create a new driver
    loop each step of the trace
        R->>D: action method(arguments)
        D->>C: call your code
        C-->>D: result
        D-->>R: error or nil
        R->>D: State()
        D->>C: read the state
        D-->>R: State of the code
        R->>R: diff with the spec state
    end
    alt all steps agree
        R-->>T: subtest passes
    else an error or a difference
        R->>R: save the trace
        R-->>T: subtest fails with the steps so far
    end
```

Two points are easy to miss:

- **All new random traces are decoded before the first driver exists.** A trace that does not fit the Go types fails the test before your code runs.
- **Each trace gets a driver of its own**, so one trace cannot affect the next through the driver.

## One step: from the trace to a method call

A trace is a list of states. Each state also says which action led to it, and which values the step picked with `nondet`. In the spec of the bank, a step picks an amount and passes it to an action:

```quint
action step = {
  nondet amount = 1.to(3).oneOf()
  any { deposit(amount), withdraw(amount), withdrawRefused(amount) }
}
```

Here the step picked 3, and quint chose `deposit`:

```mermaid
flowchart LR
    subgraph step["One step in the trace"]
        action["action taken<br/>deposit"]
        picks["picks<br/>amount = 3"]
        state["state after the step<br/>balance = 3<br/>ledger = [3]"]
    end

    action -->|"look up by name"| handler["Handler<br/>for deposit"]
    picks -->|"decode into Go types"| handler
    handler --> method["driver.Deposit(ctx, 3)"]
    method --> code["Your account"]
    code --> impl["driver.State()<br/>Balance 3, Ledger [3]"]
    state -->|"decode into State"| want["Spec state<br/>Balance 3, Ledger [3]"]
    impl --> diff{"equal?"}
    want --> diff
    diff -->|yes| nextstep["next step"]
    diff -->|no| fail["fail, and print<br/>both values"]
```

quint records picks, not arguments. The generator therefore works out from the spec which pick fills which parameter, and writes that mapping into the handler table. The two names are the same in this spec, but they do not have to be.

The comparison follows Quint, not Go. For example, the order of the elements in a set does not matter.

## The order of a run

A run replays old failures first. It looks for new ones only if the old ones are gone.

```mermaid
flowchart TD
    start["Run starts"] --> fresh{"Generated code<br/>up to date?"}
    fresh -->|no| stop1["Fail: generate again"]
    fresh -->|yes| saved["Replay the saved traces"]
    saved --> savedok{"All pass?"}
    savedok -->|no| stop2["Fail: no new traces"]
    savedok -->|yes| random["Ask quint for random traces<br/>and replay them"]
    random --> randomok{"All pass?"}
    randomok -->|no| save["Save the failing trace<br/>and stop replaying"]
    randomok -->|yes| obs["For each observation, ask quint<br/>for a trace that reaches it,<br/>and replay that trace"]
    obs --> obsok{"All reached,<br/>and all pass?"}
    obsok -->|"a trace fails"| save
    obsok -->|"one not reached"| stop3["Fail: spec or options"]
    obsok -->|yes| covered{"Every action<br/>was in a trace?"}
    covered -->|no| stop4["Fail: untested actions"]
    covered -->|yes| pass["Pass"]
    save --> failed["Fail: the next run<br/>starts with this trace"]
```

- **Saved traces** are files in your source tree. Commit them, and a bug that was found once stays covered.
- **Observations** are states that the spec declares as important. Random traces can miss them, so each gets a search of its own.
- **Invariants** of the spec are checked by quint while it makes the traces. If the spec breaks one, the test fails with a message about the spec, and the replay still goes on.

Options can turn off saved traces, observations and the check for untested actions.

A spec can also be replayed from `quint test`, which gives the trace of one `run` definition instead of random ones. [`examples/counter`](../examples/counter) does that. It has no saved traces and no observations.

## Without generated code

If the generator refuses a spec that you cannot change, you can fill the handler table yourself. Everything after the table is the same code.

```mermaid
flowchart TD
    subgraph a["Generated path"]
        spec1["Quint spec"] --> gen["gonnect-gen<br/>checks the spec"]
        gen --> pkg["Generated types<br/>and handlers"]
        drv["Your driver<br/>one method per action"] --> pkg
    end
    subgraph b["Path by hand"]
        types["Your state and<br/>pick structs"] --> on["One On call<br/>per action"]
    end
    pkg --> table["Handler table"]
    on --> table
    table --> run["Same run: traces, decode,<br/>call, State, diff"]
```

With the generated path, the Go compiler finds a missing method or a wrong parameter type. By hand, a wrong name shows only when a trace reaches it. [`examples/bankbyhand`](../examples/bankbyhand/bank_test.go) replays the bank spec this way.

## Where the code is

| Package | What it does |
|---|---|
| `gonnect` (the root) | The options of a run, and Go types for Quint types that Go lacks |
| `cmd/gonnect-gen` | The generator command |
| `internal/gen` | The phases of the generator |
| `replay` | The handler table, the decoder, the run, the diff and the saved traces |
| `internal/quint` | The quint commands that a run needs |
| `internal/quintversion` | The versions of quint that gonnect supports |
| `cmd/gonnect-smoke` | Checks an installed quint against what gonnect relies on |
