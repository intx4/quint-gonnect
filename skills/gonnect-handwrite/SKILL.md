---
name: gonnect-handwrite
description: Fallback for gonnect (github.com/intx4/quint-gonnect) without generated code. Registers the actions of a Quint spec by hand with replay.NewTable and On. Use only after gonnect-gen has refused the spec and no cure in the gonnect guide fits, or when a Go test already calls replay.SpecFile. For a first refusal, use the skill gonnect-spec. For any other work with Quint and Go, use the skill gonnect.
---

# Replay a Quint spec without generated code

This path accepts specs that the generator refuses. It costs the checks that the generator makes. A wrong name or a missing action shows only when a trace reaches it, and a value that the trace lacks may not show at all.

## 1. Read the documentation of the installed version

```sh
go list -m -f '{{.Dir}}' github.com/intx4/quint-gonnect
```

In that directory, read:

- the section on registering the actions by hand in `docs/writing-specs.md`. It has the Go type for each Quint type and the message for each common mistake.
- `examples/bankbyhand/bank_test.go`, a complete test to copy the structure from.

## 2. Confirm that you need it

Go on only if both are true:

- `gonnect-gen` refused this spec, and you have its message.
- You looked the message up in the guide, and the cure does not fit or nobody may change the spec.

Otherwise go back to the skill `gonnect-spec`. The usual cure is a small rewrite of the spec, and it is worth more than this fallback.

An existing test that calls `replay.SpecFile` already took this path. Check whether the generator accepts the spec now. If it does, tell the user that the test can move to the generated path.

## 3. Look at a real trace

You name everything yourself, so take the names from quint and not from the spec text. Create a temporary directory outside the repository, and run this in the directory of the spec:

```sh
quint run <spec>.qnt --mbt --max-samples 20 --n-traces 20 --out-itf '<tmp>/{seq}.itf.json'
```

A short script or `jq` can collect the distinct values. In the files, note:

- each state variable, with its exact name. A variable of an imported module can have a prefix.
- each value of `mbt::actionTaken`. If a step has an empty name, or one name for several different steps, this path cannot tell them apart either.
- for each action, which entries of `mbt::nondetPicks` are `Some`.

Then compare with the refusal, and decide whether a handler can still be right:

- If a value is missing from the trace, your handler does not get it either. Leave this path unless the handler can do without that value.
- If the step changes something outside the named action, the handler hears only the name. Go on only if the name and the picks still determine every change of that step.

## 4. Write the test

Put it in a `_test.go` file in the package directory of the code under test, with an external test package. The example lies in another directory, so its path to the spec differs from yours.

1. Define the state struct, with one exported field for each state variable. The `itf` tag is the name in the trace.
2. Define a driver type with a `State` method that returns this struct. Read every field from the code under test, never from what the driver was told.
3. Define one struct for each set of picks, with an `itf` tag for each pick. Use `struct{}` for an action without picks. For a pick that only some steps make, use a pointer and the tag option `optional`.
4. Create the spec value with `replay.SpecFile`. The path is relative to the test file.
5. If the spec declares observations, list their names in `spec.Observations`. Nothing else reads them from the spec.
6. If a sum type has variants that carry a value, declare an interface and a type for each variant, and list them in `spec.Sums`.
7. Create the table, with a constructor that returns a fresh driver.
8. Call `On` once for each action, `init` included. In the handler, call the real code and return any error that it gives, because the spec allowed this step. If the action stands for a refused call, return an error unless the code refuses it in the right way.
9. Call `Run` on the table, with the zero `gonnect.RunOptions{}` to start with. quint checks the invariants that the spec declares during this run, as on the generated path.

To leave a variable out on purpose, name it in `spec.Skipped`. First check that no invariant and no observation reads it, directly or through a definition. The generator would refuse that, and here nothing does.

## 5. Run and check

1. Run `go test -count=1 .`. Always use `-count=1` after a change in a file that the spec imports.
2. Fix mistakes in names and types from the messages. The guide lists them.
3. Compare your `On` calls with the actions of the spec, one by one. An action that no trace reached, and that has no `On` call, is not reported.
4. Plant one small bug in the code under test and run again. The test must fail. Copy the file first if it has uncommitted changes. Undo the bug and delete the trace that this run saved, under `testdata/<TestName>/` beside the test.

To read a failure and to decide between spec, code and driver, follow the steps "Run, and read a failure" and "Keep the trace" of the skill `gonnect`.

## 6. Tell the user what is lost

Put this in your report, and a short form of it in a comment on the test:

- why the generator refused the spec, with its message,
- that the compiler does not check the names, the picks and the types against the spec,
- which variables are skipped and which observations are listed by hand,
- that somebody has to compare the table with the spec after each change of the spec.
