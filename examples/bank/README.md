# A bank account, and a test of its test

This example tests a small account in memory with gonnect, and then uses mutation testing to find out what the gonnect test would miss. You need quint and Go. The mutation testing tool, [gremlins](https://github.com/go-gremlins/gremlins), needs no installation.

gonnect sees the account only through the driver. If `State()` leaves something out, a wrong account can pass, and gonnect cannot tell. Gremlins makes small changes to `bank.go`, one at a time, and runs the test on each changed copy, called a mutant. A mutant that fails the test is killed. A mutant that passes has lived, and shows a change that the test does not notice.

## A refused call is its own action

The account refuses a withdrawal that is larger than the balance. The spec has one action for each outcome, with guards that exclude each other: `withdraw` needs `amount <= balance`, and `withdrawRefused` needs `amount > balance` and changes nothing. The action name in the trace therefore says which outcome the spec expects, and the spec needs no variable such as `lastResult`.

In the driver, both methods call `Account.Withdraw`. `Withdraw` returns any error, which fails the replay. `WithdrawRefused` returns an error unless it got `ErrInsufficientFunds`.

## Run the test

In this directory, run:

```text
$ go test -count=1 .
ok  	github.com/intx4/quint-gonnect/examples/bank	0.485s
```

## Run gremlins

In this directory, run:

```sh
go run github.com/go-gremlins/gremlins/cmd/gremlins@v0.10.2 unleash .
```

The path limits the run to this directory, so gremlins does not run the other tests of the repository. The output ends with:

```text
        KILLED INVERT_ASSIGNMENTS at bank.go:22:12 [examples/bank/bank.go:Account.Deposit:INVERT_ASSIGNMENTS#1]
        KILLED INVERT_NEGATIVES at bank.go:33:30 [examples/bank/bank.go:Account.Withdraw:INVERT_NEGATIVES#1]
        KILLED INVERT_ASSIGNMENTS at bank.go:32:12 [examples/bank/bank.go:Account.Withdraw:INVERT_ASSIGNMENTS#1]
        KILLED CONDITIONALS_BOUNDARY at bank.go:29:12 [examples/bank/bank.go:Account.Withdraw:CONDITIONALS_BOUNDARY#1]
        KILLED CONDITIONALS_NEGATION at bank.go:29:12 [examples/bank/bank.go:Account.Withdraw:CONDITIONALS_NEGATION#1]
        KILLED REMOVE_SELF_ASSIGNMENTS at bank.go:22:12 [examples/bank/bank.go:Account.Deposit:REMOVE_SELF_ASSIGNMENTS#1]
        KILLED REMOVE_SELF_ASSIGNMENTS at bank.go:32:12 [examples/bank/bank.go:Account.Withdraw:REMOVE_SELF_ASSIGNMENTS#1]

Mutation testing completed in 1 second 358 milliseconds
Killed: 7, Lived: 0, Not covered: 0
Timed out: 0, Run timed out: 0, Not viable: 0, Skipped: 0, Errored: 0
Test efficacy: 100.00% (7/7)
Mutator coverage: 100.00% (7/7)
```

Gremlins found seven places to change, all in `bank.go`, and the test noticed every change. The generated package has no code that gremlins can change.

- **Saved traces.** Gremlins compiles each mutant in place of `bank.go`, but runs the test in this directory. By default, gonnect would save the failing trace of each killed mutant under `bankmbttest/testdata/`. The test sets `NoSavedTraces`, so a run leaves no files in the repository. If your own test saves traces, delete the new files after a gremlins run. They come from mutants, not from bugs of your code.
- **Seed.** The test sets none. In 30 runs with random seeds, gremlins gave the same seven results each time. If a mutant of yours is killed in some runs only, few traces reach it. Raise `Traces`, or declare an `observation` for that state.
- **Timeouts.** The defaults are enough here. Gremlins stops a mutant after five times the duration of its first run on the unchanged code, and allows at least 5 seconds. If it reports `RUN TIMED OUT` for your code, add `--timeout-min=1m`.

## Make the driver blind

Now hide the ledger from gonnect, to see what gremlins says about a weaker test. Edit two lines of `bank_test.go`:

```go
//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec bank.qnt -skip ledger
```

```go
return bankmbttest.State{Balance: d.account.Balance()}, nil
```

Run `go generate .`. The gonnect test still passes. The same gremlins command now ends with:

```text
        KILLED REMOVE_SELF_ASSIGNMENTS at bank.go:32:12 [examples/bank/bank.go:Account.Withdraw:REMOVE_SELF_ASSIGNMENTS#1]
        KILLED INVERT_ASSIGNMENTS at bank.go:32:12 [examples/bank/bank.go:Account.Withdraw:INVERT_ASSIGNMENTS#1]
        KILLED REMOVE_SELF_ASSIGNMENTS at bank.go:22:12 [examples/bank/bank.go:Account.Deposit:REMOVE_SELF_ASSIGNMENTS#1]
        KILLED INVERT_ASSIGNMENTS at bank.go:22:12 [examples/bank/bank.go:Account.Deposit:INVERT_ASSIGNMENTS#1]
        KILLED CONDITIONALS_BOUNDARY at bank.go:29:12 [examples/bank/bank.go:Account.Withdraw:CONDITIONALS_BOUNDARY#1]
        KILLED CONDITIONALS_NEGATION at bank.go:29:12 [examples/bank/bank.go:Account.Withdraw:CONDITIONALS_NEGATION#1]
         LIVED INVERT_NEGATIVES at bank.go:33:30 [examples/bank/bank.go:Account.Withdraw:INVERT_NEGATIVES#1]
           not caught by: github.com/intx4/quint-gonnect/examples/bank.TestBank

Mutation testing completed in 1 second 455 milliseconds
Killed: 6, Lived: 1, Not covered: 0
Timed out: 0, Run timed out: 0, Not viable: 0, Skipped: 0, Errored: 0
Test efficacy: 85.71% (6/7)
Mutator coverage: 100.00% (7/7)
```

One mutant that was killed before now lives. It writes a withdrawal to the ledger as a positive amount:

| Line of `bank.go` | Change | With the ledger | Without the ledger |
|---|---|---|---|
| 22 | `a.balance += amount` to `-=` | killed | killed |
| 22 | `a.balance += amount` to `=` | killed | killed |
| 29 | `amount > a.balance` to `>=` | killed | killed |
| 29 | `amount > a.balance` to `<=` | killed | killed |
| 32 | `a.balance -= amount` to `+=` | killed | killed |
| 32 | `a.balance -= amount` to `=` | killed | killed |
| 33 | `-amount` to `+amount` | killed | **lived** |

To go back, undo the two edits and run `go generate .` again.

## Read a mutant that lived

Start from the line and the change that gremlins prints, and ask which of these is true:

1. **The driver cannot see it.** The mutant changes something that `State()` or an action method does not report, like the ledger above. Report it, and stop skipping the variable.
2. **The traces do not reach it.** The change matters only in a state that no trace had. Declare an `observation` for that state, or raise `Traces` or `MaxSteps`.
3. **The spec does not model it.** The mutant changes behaviour that the spec says nothing about. Extend the spec, or test that behaviour with an ordinary Go test.
4. **It is not a bug.** The changed code behaves the same for every input. Nothing can kill such a mutant, so ignore it.

## What this does not prove

Seven killed mutants out of seven do not prove that the account is correct, or that the test would catch every bug. Gremlins makes only a few kinds of small change, such as another operator. It does not delete a statement, for example. If you delete line 33, so that a withdrawal never reaches the ledger, the blind test passes as well, and gremlins never tries that. The full test fails.

Mutation testing also says nothing about the spec. If the spec is wrong and the code agrees with it, every mutant can be killed.
