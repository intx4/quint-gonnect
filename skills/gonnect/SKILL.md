---
name: gonnect
description: Test Go code against a Quint spec with gonnect (github.com/intx4/quint-gonnect). Covers the whole path from the spec to a passing test, such as running gonnect-gen, implementing the generated Driver and State, running the replay test, and deciding whether a failure is a bug in the spec or in the code. Use whenever a Go project has a *mbttest package, a go:generate line with gonnect-gen or a "states diverge" failure, or when the user asks for model-based testing of Go code with Quint. If the task is only the .qnt spec, or a refusal of gonnect-gen, use the skill gonnect-spec.
---

# Test Go code against a Quint spec

gonnect asks quint for traces of a spec, performs each step on the Go code through a driver, and compares the states after every step. The generator writes the driver interface. You write the spec, the driver and the test.

The spec is the reference. The value of the test is that the spec and the code were written separately, so do not bend one to match the other without a reason that you can state.

## 1. Find the documentation of the installed version

The rules and messages belong to a version of gonnect. Read them from the version that the module uses, not from memory:

```sh
go list -m -f '{{.Dir}}' github.com/intx4/quint-gonnect
```

If the module does not have gonnect yet, run `go get github.com/intx4/quint-gonnect` first. Below, `$GONNECT` is the printed directory.

- `$GONNECT/docs/writing-specs.md` is the guide: a checklist of rules, the known gaps, and a cure for each refusal. Read its introduction and checklist now. Read a rule when you need it.
- `$GONNECT/examples/bank` is the smallest complete example. Read its spec, code and test before you write your own. `$GONNECT/examples/README.md` says what the others show.

## 2. Check quint

Run `quint --version`. The guide says which versions gonnect supports. If yours is another one, run this in the module and read the verdict:

```sh
go run github.com/intx4/quint-gonnect/cmd/gonnect-smoke
```

If a check fails and affects this spec, tell the user before you go on. A test could then be wrong without a message.

## 3. Write or adapt the spec

Use the skill `gonnect-spec`, and come back when the generator accepts the spec. If you do not have that skill, follow the checklist of the guide, and check the spec alone with `quint typecheck` and `quint run` before you write any Go. If the user did not ask you to change an existing spec, ask before you edit it.

## 4. Generate

1. Create the test file next to the spec, as `<name>_test.go`. For now it holds only the package clause, with the external test package (`package <pkg>_test`), and the `go:generate` line. Copy the line from `$GONNECT/examples/bank/bank_test.go` and change the name of the spec.
2. Run `go generate .` in that directory.
3. Read the notes that it prints. They are not errors, but each names something that the test will not see or that a driver can confuse.
4. Open the generated file and read `Driver` and `State`. Do not edit it.

Generate again after every change to the spec.

## 5. If the generator refuses the spec

Use the skill `gonnect-spec`. Without it, search the guide for a few words of the message, apply the documented cure, and generate again. If no cure fits, or nobody may change the spec, use the skill `gonnect-handwrite`.

## 6. Write the driver and the test

In the same test file:

1. Define a driver type that holds the code under test. Give it one method for each method of `Driver`.
2. In an action method, call the real code and return any error that it gives, because the spec allowed this step. If the spec says that the call is refused, return an error unless the code refuses it in the right way.
3. In `State`, read every field from the code under test. Never compute a field from what the driver was told, and never copy the logic of the spec. Such a field always agrees, and the test proves nothing.
4. Let the driver remember only what surrounds the code: the callers, the clock, the results that calls returned.
5. Add a test that passes a constructor to the generated `Run`. Return a fresh driver each time, because every trace starts from `init`. Start with the zero `gonnect.RunOptions{}`. `examples/bank` turns saved traces off for a reason of its own, so do not copy its options.

If the code hides state that the spec has, ask whether to add a read-only accessor. Skip the variable only if the implementation cannot observe it.

## 7. Run, and read a failure

Run `go test .` in the directory of the test. A failure prints the step, the values of the spec and the code, the steps before it, and a seed that reproduces it.

Replay the printed steps by hand, in the spec and in the code, up to the step that failed. Then decide:

- **The spec is wrong.** It breaks its own invariant, or it says something that nobody wants. Fix the spec first, check it alone, and generate again.
- **The code is wrong.** The spec says what is wanted, and the code does something else. Fix the code. If the task was only to test it, report the bug and leave the code alone.
- **The driver is wrong.** It calls the wrong function, or reports a value that the code does not have. Fix the driver.
- **The run is too small.** No trace reached an action or an observation. Raise the budget in the run options, or correct the spec.

If the spec and the code disagree and nothing says which one is meant, ask the user. Do not change the spec to make the test green.

## 8. Keep the trace

gonnect saves a failing trace beside the generated code and replays it first from then on.

1. After the fix, run `go test -count=1 .` again. The saved trace must pass, and then the new traces.
2. Keep the saved file for the commit. It is the regression test for this bug.
3. Delete a saved trace only if the spec changed on purpose and the trace shows the old behaviour.

## 9. Check that the test can fail

A test that has never failed may check nothing. If the run has passed from the start, plant one small bug in the code under test, such as a wrong sign, and run the test. It must fail. Copy the file first if it has uncommitted changes. Then undo the bug and delete the trace that this run saved. The failure output names the file.

Report to the user what the test compares and which variables it skips. A passing run means that every action occurred, but it does not list what else the traces missed. Name the inputs that the spec never picks, and the cases inside an action that no observation asks for.
