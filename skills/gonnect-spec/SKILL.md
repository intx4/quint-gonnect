---
name: gonnect-spec
description: Write or review the Quint spec for a gonnect test (github.com/intx4/quint-gonnect), without the Go driver. Use when the task is the .qnt file itself, such as writing a spec that gonnect can drive from Go code or from a description, reviewing, fixing or adapting an existing .qnt spec for gonnect, or curing a refusal or a note of gonnect-gen. For the driver, the replay test or a "states diverge" failure, use the skill gonnect. If no documented cure fits, use gonnect-handwrite.
---

# Write or review a Quint spec for gonnect

A spec can be correct Quint and still be impossible to replay, because its traces lack something that the driver needs. `gonnect-gen` decides whether a spec can be replayed, not your memory of the rules. This skill has two entry points, and both use the loop in section 2:

- **There is no spec yet.** Do section 1, write the spec as in section 3, run the loop, and finish with section 6.
- **There is a spec.** Do section 1, review it as in section 4, which runs the loop, and finish with sections 5 and 6.

## 1. Find the generator and the guide

The rules belong to a version of gonnect. In the Go module of the user, find the version that it uses:

```sh
go list -m -f '{{.Dir}}' github.com/intx4/quint-gonnect
```

Below, `$GONNECT` is the printed directory. If the module does not have gonnect, run `go get github.com/intx4/quint-gonnect` there. For a review, do that in a temporary module instead, because `go get` changes `go.mod`.

`$GONNECT/docs/writing-specs.md` is the guide. It is long, so read it in parts:

- Now: the introduction and the checklist.
- When you write a new spec: each rule of the checklist that your spec touches, before you write that part. The titles alone are not enough.
- When a refusal or a note comes up: the rule that quotes it. Do not apply a cure from memory.
- Before you tell the user what a test will catch: the list of known gaps.

Run `quint --version`. If the generator warns about the version, do what the warning says.

## 2. The loop

Work in a temporary directory outside the repository, `$TMP` below, so that a trial never touches the user's files. For an existing spec, copy its directory to `$TMP/work`, with every file that the spec imports. Make a second copy that you never edit, for section 5. Write a new spec directly in `$TMP/work`.

Run the generator from the directory of the user's module. Give the output file a directory of its own, because the name of that directory becomes the Go package:

```sh
go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec "$TMP/work/<spec>.qnt" -out "$TMP/out/<spec>.go"
```

If a `go:generate` line for this spec exists, use its other flags too. The answer depends on them. `-h` lists the flags.

1. Run `quint typecheck` on the copy. Fix errors of the language first.
2. Run the generator. Write down each refusal: the place, the message and the rule.
3. For each refusal, search the guide for a few words of the message, without the names from the spec. Read the rule that quotes it.
4. Apply the documented cure to the copy. If the guide offers several, take the one that leaves the behaviour of the spec as it is.
5. Go back to step 1, until the generator writes a file. It checks in stages and stops after the first stage that finds a problem. So one run does not show every refusal, and a cure can bring up new ones.
6. Read the notes of the successful run. The generator prints them only when it accepts the spec. Look each one up. In a new spec, cure it if you can. In a review, a note is a finding for the report. Tell the user about each note that stays.
7. Open the generated file and read `Driver` and `State`. Ask of each method whether its parameters are enough to make the call, and of each field whether a driver could read it from the real code.
8. Run `quint run` on the copy. It checks the declared invariants, and the output names those that it checked. Do not pass `--seed` without `--max-samples`. quint then tries a single trace, and still reports that it found no violation. Run `quint test` if the spec has `run` definitions.

Do not silence a refusal by removing or skipping a variable or an action that the test should check.

If no cure fits, or nobody may change the spec, stop the loop. Go on with the skill `gonnect-handwrite`, and give it the message and the rule that you tried.

## 3. Write a new spec

If your environment has a skill for modelling in Quint, use it for the language and the method. This section adds only what gonnect needs. `$GONNECT/examples/bank/bank.qnt` is the smallest example, and `$GONNECT/examples/dnsplan/dnsplan.qnt` has several actors.

Decide these points before you write. If you cannot tell what is wanted from the code or the description, ask the user. If nobody can answer, choose the narrower model, and report the choice and what it leaves out.

1. **What can a caller observe?** These things become the state variables. For each one, know how the driver gets it: from the real code, or from what a call returned. Leave out private fields and caches.
2. **What are the operations?** Give each one an action of its own.
3. **What are the inputs?** Pick them in `step` and pass them as parameters. Choose small sets that still reach the limits, such as an amount that is larger than the balance.
4. **How does a refused call appear?** A refusal is behaviour, so a trace must contain it. Make it an action of its own, or store the result of the call in the state. Read the rule about what the driver must remember before you choose. An action of its own also makes a run fail if no trace refuses a call.
5. **What must always hold?** Declare it as an `invariant`.
6. **Which rare states would you test by hand?** Declare each as an `observation`.

Take the intended behaviour from documentation, names and the user, not only from the lines of the code. A spec that repeats the implementation also repeats its bugs. If the code seems wrong, write what is wanted and report the difference.

Then write the spec, go through the checklist, and run the loop. When the loop ends, move the spec to its place next to the Go code.

## 4. Review an existing spec, then patch it

Run the whole loop on the copy first. That finds every refusal, and gives you a tested patch. Do not edit the user's file yet.

Then look for what the generator cannot see. Check each of these:

- **A variable that no driver could read.** Look for its counterpart in the Go code. If there is no code yet, put the question in the report.
- **A missing invariant.** Look for properties in comments, and for a property that the spec states but that `quint run` does not name as checked.
- **A missing observation.** Look for a rare state that matters and that nothing asks for.
- **An action or a path that no trace reaches.** For each doubtful one, pass a condition that holds only after it to `quint run --observation`. A miss means that the state is impossible, or rare, or needs longer traces. Read the guards, and try again with a larger `--max-steps`. If only that helps, a test with default options misses it too.
- **A spec that restates the implementation.** Look for private steps, internal names, or the same branches as the code.

Write the report before any edit. Give each finding a short section with:

- **Place.** File and line in the user's file, not in the copy.
- **Problem.** What a test would miss or get wrong.
- **Rule.** The heading in the guide, or "none".
- **Generator.** It refuses the spec, only notes the problem, or says nothing.
- **Patch.** The proposed change, as a short diff.

Say which patches change the behaviour of the spec, or what a test checks. A new invariant does the second.

If the user asked only for a review, stop here. Otherwise patch only what the user asked for or approved. A request to make gonnect accept the spec covers the cures of the refusals. It does not cover the notes or the other findings. Start with the smallest change, and run the loop again on the user's file, with the output still in the temporary directory.

## 5. Check that a patch kept the behaviour

Compare the untouched copy with the patched spec.

1. `quint typecheck` passes, and `quint run` finds no violation. Pass a property that is only a `val` with `--invariants`. Naming invariants replaces the declared ones, so run it once with and once without.
2. The same invariants hold in both. This does not show that the patch lost no behaviour, because a spec that does less breaks fewer invariants.
3. The same observations are reached in both. If the spec declares none, pass a few conditions to `--observation`, such as one for each variable that changes. This finds lost behaviour.
4. For each action that you changed, write a temporary `run` that takes fixed steps and expects the exact state after them, in both specs. Include a step that a guard refuses. The calls may differ, but the expected states must not.
5. The existing `run` tests pass. If a cure changed the parameters or the assignments of an action, adapt the calls and keep every `expect` as it was.
6. The user reads the diff.

quint runs random traces here. Tell the user plainly that these checks are evidence, and not a proof that the two specs are equivalent.

Look for saved traces, `*.itf.json` files under `testdata`. After a rename of an action or a pick, or a change of behaviour, an old trace may no longer fit. Search the guide for "saved trace" before you delete one, and name each file that you delete.

## 6. Hand over

When the spec is accepted, hand over to the skill `gonnect` for the driver and the test. Report the variables that the test will not compare, the known gaps that apply to this spec, and the findings that you did not patch.
