<p align="center">
  <img src="static/assets/gonnect.jpeg" alt="gonnect: a robot reads a blueprint while a gopher writes the code" width="720">
</p>

<p align="center">
  <a href="https://github.com/intx4/quint-gonnect/actions/workflows/ci.yml"><img src="https://github.com/intx4/quint-gonnect/actions/workflows/ci.yml/badge.svg?branch=main" alt="CI"></a>
  <a href="https://pkg.go.dev/github.com/intx4/quint-gonnect"><img src="https://pkg.go.dev/badge/github.com/intx4/quint-gonnect.svg" alt="Go Reference"></a>
  <a href="LICENSE"><img src="https://img.shields.io/badge/license-MIT-blue.svg" alt="License: MIT"></a>
</p>

# quint-gonnect

quint-connect, but for Go.

gonnect checks that Go code behaves as its [Quint](https://quint-lang.org) spec says. Quint generates traces from the spec. gonnect replays each trace against your code, one step at a time, and compares the state of your code with the state of the spec after every step.

It is a Go port of the idea behind [quint-connect](https://github.com/quint-co/quint-connect), which does the same for Rust.

## Quick start

```sh
git clone https://github.com/intx4/quint-gonnect && cd quint-gonnect
npm install -g @informalsystems/quint@0.35.0     # supported quint: 0.35.0; Go >= 1.27
cd examples/bank && go test -v .                 # about 5 seconds with an empty build cache
```

The test replays 100 random traces of a Quint spec against a small bank account in Go. quint may download its evaluator the first time that it runs, which takes longer.

To use gonnect in your own module, run this in it:

```sh
go get github.com/intx4/quint-gonnect
```

The core module has no dependencies outside the standard library. Docker is needed only for the `examples/mongolock` tests.

**Another version of quint.** gonnect relies on behaviour that quint does not document. With a version other than 0.35.0, the generator prints a warning and goes on. To check the quint that you have installed, run this in a module that requires gonnect. It takes about 15 seconds:

```sh
go run github.com/intx4/quint-gonnect/cmd/gonnect-smoke
```

It prints one line for each check. If all pass, you can ignore the warning. If one fails, it says which specs are affected. The [guide](docs/writing-specs.md#another-version-of-quint) says what the checks do not prove.

## Walkthrough

This is [`examples/bank`](examples/bank), a bank account that refuses to go below zero. [How gonnect works](docs/ARCHITECTURE.md) shows the same path as diagrams.

### 1. The spec

The actions take their inputs as parameters, and `step` picks them. This is part of [`bank.qnt`](examples/bank/bank.qnt):

```quint
var balance: int
/// One entry for each movement, negative for a withdrawal.
var ledger: List[int]

action withdraw(amount: int): bool = all {
  amount <= balance,
  balance' = balance - amount,
  ledger' = ledger.append(-amount),
}

action step = {
  nondet amount = 1.to(3).oneOf()
  any { deposit(amount), withdraw(amount), withdrawRefused(amount) }
}
```

Not every Quint spec can be replayed. [Writing specs that gonnect can drive](docs/writing-specs.md) has the rules, each with an example.

### 2. Generate

Put this line in a Go file next to the spec, and run `go generate ./...`:

```go
//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec bank.qnt
```

It writes `bankmbttest/bank_gonnect.go`. Without its comments, the part that you use is:

```go
type Driver interface {
	Init(ctx context.Context) error
	Deposit(ctx context.Context, amount int) error
	Withdraw(ctx context.Context, amount int) error
	WithdrawRefused(ctx context.Context, amount int) error
	State(ctx context.Context) (State, error)
}

type State struct {
	Balance int   `itf:"balance"`
	Ledger  []int `itf:"ledger"`
}

func Run(t *testing.T, newDriver func(t *testing.T) Driver, opts gonnect.RunOptions)
```

Commit the file and do not edit it. Run `go generate` again after every change to the spec. A test fails at the start if the generated file is older than the spec.

### 3. Write the driver

Each method performs one spec action on the real code. `State` reports what the code looks like now, in the shape of the spec:

```go
type driver struct{ account bank.Account }

func (d *driver) Withdraw(_ context.Context, amount int) error { return d.account.Withdraw(amount) }

func (d *driver) WithdrawRefused(_ context.Context, amount int) error {
	if err := d.account.Withdraw(amount); !errors.Is(err, bank.ErrInsufficientFunds) {
		return fmt.Errorf("want %q, got %v", bank.ErrInsufficientFunds, err)
	}
	return nil
}

func (d *driver) State(context.Context) (bankmbttest.State, error) {
	return bankmbttest.State{Balance: d.account.Balance(), Ledger: d.account.Ledger()}, nil
}
```

A new action in the spec, or a parameter with a new type, stops the driver compiling until it follows.

### 4. Run

```go
func TestBank(t *testing.T) {
	bankmbttest.Run(t, func(*testing.T) bankmbttest.Driver { return &driver{} }, options)
}
```

Each trace is a subtest, and each gets a new driver. The `options` of this example only turn saved traces off.

### 5. What a failure looks like

Suppose that `Withdraw` in `bank.go` writes `amount` to the ledger instead of `-amount`. The test then fails:

```text
--- FAIL: TestBank/trace_0 (0.00s)
    replay.go:76: step 2, withdraw: states diverge
        ledger
          spec: [2, -1]
          impl: [2, 1]
        after these steps:
          0. init()
          1. deposit(amount: 2)
          2. withdraw(amount: 1)
        reproduce with QUINT_SEED=0x4 go test -run '^TestBank$'
        quint 0.35.0
```

By default, gonnect saves a failing trace beside the generated code, under `<spec>mbttest/testdata/<TestName>/`. Commit it. Later runs replay it first, so the bug stays covered after the fix.

[`examples/mongolock`](examples/mongolock/README.md) is the realistic example: a lease lock on MongoDB that ships with a real bug, and the saved trace that catches it.

### 6. Name the states that matter

Random traces can miss a rare state. If a state matters, declare an `observation` for it in the spec. Each run then asks quint for a trace that reaches it and replays that trace too. If quint finds none, the test fails. [Rule 13](docs/writing-specs.md#13-declare-an-observation-for-each-state-that-a-run-has-to-test) of the guide has the details.

### If the generator refuses your spec

The message names the place in the spec and usually the cure. If you cannot change the spec, you can [register the actions by hand](docs/writing-specs.md#fallback-register-the-actions-by-hand), without generated code and without its checks.

## What gonnect checks, and what it does not

- It checks that the code matches the spec on the traces that quint generated. It does not prove the code correct.
- It does not check the spec. Use `quint run --invariant` or `quint verify` for that. If a run meets a violated `invariant` of the spec, gonnect reports it first, because a wrong spec makes the replay meaningless.
- It sees your code only through `State()` and the errors that the driver returns. If `State()` leaves something out, a wrong implementation can pass, and gonnect cannot tell. Mutation testing can show such a gap: [`examples/bank`](examples/bank/README.md) runs gremlins on a gonnect test.
- It replays one step at a time. It does not test truly concurrent calls.
- A test never skips. A missing `quint`, a missing Docker daemon or a run that replays nothing fails.
- The generator refuses a spec when a trace could not give the driver everything it needs. It does not guess. The cure is usually a small change to the spec, and the message says which.

The [known gaps](docs/writing-specs.md#known-gaps) list what is unsupported or weaker than you might expect.

## Options

`gonnect.RunOptions`:

| Field | Meaning |
|---|---|
| `Traces` | Number of traces to generate. 100 if zero. |
| `MaxSteps` | Longest trace. Quint's default if zero. |
| `Seed` | Seed for quint, such as `"0x2a"`. Random if empty. The environment variable `QUINT_SEED` wins over it. |
| `AllowUnexercised` | Accept actions that no trace reached. Otherwise they fail the test. |
| `ObservationSamples` | Number of traces that quint may try for each `observation` of the spec. 10000 if zero. |
| `NoObservations` | Do not look for the observations of the spec. |
| `TraceDir` | Directory of saved failing traces. Default: `testdata/<TestName>` in the directory of the generated code. |
| `NoSavedTraces` | Neither save failing traces nor replay saved ones. |

`gonnect-gen` flags: `-spec`, `-main`, `-init`, `-step`, `-skip`, `-action-var`, `-out`, `-package`. Run `go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -h` for their meaning.

## Documentation

- [Writing specs that gonnect can drive](docs/writing-specs.md): the rules for specs, and the known gaps.
- [How gonnect works](docs/ARCHITECTURE.md): diagrams of the generator, a test run and one step.
- [Why gonnect has this shape](docs/DESIGN.md): prior art, the costs of generated code, and a comparison with quint-connect.
- [`docs/adr/`](docs/adr): why each design decision was taken, and the proposals that were rejected.
- [`skills/`](skills): three skills that teach a coding agent to use gonnect.
- [`examples/`](examples): `mongolock` (real database, real bug), `branches` (state in imported modules), `turnstile` (`-skip`), `counter` (`quint test` mode), `bank` (mutation testing), `bankbyhand` (the same spec without generated code, as a fallback), `dnsplan` (a missing fencing check, caught by a saved trace), `jobqueue`, `twospecs` (two specs in one test package).

## Development

`./scripts/lint.sh` runs `go vet` and `golangci-lint` on the root module and on `examples/mongolock` with the Go version of `go.mod`. The first run installs the linter in `.bin/`.

`./scripts/check-generated.sh` regenerates every `*_gonnect.go` file and fails if one differs from the committed copy. CI runs it too. Run it locally, on a clean working tree, after you change the generator or an example. [`examples/README.md`](examples/README.md) lists what to do when you add an example.

`./scripts/check-guide.sh` checks that every spec, message and signature quoted in [`docs/writing-specs.md`](docs/writing-specs.md) is real, and that the links inside the guide work. It runs the generator and the tests on the small specs in `scripts/guide/probes` and compares their output with the guide. It needs `python3` and quint 0.35.0. CI does not run it. Run it after you change the guide, the generator or a message of a run.

## License

MIT. See [LICENSE](LICENSE).
