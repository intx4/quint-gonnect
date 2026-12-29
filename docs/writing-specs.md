# Writing specs that gonnect can drive

This guide is for you if you know Quint and Go, and are about to write a spec for gonnect or adapt one. Each rule shows a spec that breaks it, the message that you get, and the fix.

A spec can be correct Quint and still be impossible to replay. The reason is in what quint 0.35.0 records for each step of a trace:

- the values of the state variables,
- the name of one action,
- the values that the step chose with `nondet`, one per name.

Quint does not record arguments, results or calls. Everything else that the driver needs has to be in one of these three places.

The messages below are the output of `gonnect-gen` and `go test`, with paths cut to the file name. [ARCHITECTURE.md](ARCHITECTURE.md) shows how the generator and a run work, and the [README](../README.md) lists the options of a run.

## Checklist

1. [Pass only `nondet` picks to actions](#1-pass-only-nondet-picks-to-actions).
2. [Give each pick of a step its own name](#2-give-each-pick-of-a-step-its-own-name).
3. [Give parameters of the same kind distinct alias types](#3-give-parameters-of-the-same-kind-distinct-alias-types).
4. [Call one named action in each branch of `any`](#4-call-one-named-action-in-each-branch-of-any).
5. [Choose names that work in Go](#5-choose-names-that-work-in-go).
6. [Declare an `invariant` if a run has to check it](#6-declare-an-invariant-if-a-run-has-to-check-it).
7. [Store what the driver must remember in the state](#7-store-what-the-driver-must-remember-in-the-state).
8. [Skip only what the implementation cannot observe](#8-skip-only-what-the-implementation-cannot-observe).
9. [Wrap the actions of instantiated modules](#9-wrap-the-actions-of-instantiated-modules).
10. [Make every action reachable](#10-make-every-action-reachable).
11. [Record the action yourself for `quint test`](#11-record-the-action-yourself-for-quint-test).
12. [Avoid the unsupported shapes](#12-avoid-the-unsupported-shapes).
13. [Declare an `observation` for each state that a run has to test](#13-declare-an-observation-for-each-state-that-a-run-has-to-test).
14. [Assign every variable in `init` and in every action](#14-assign-every-variable-in-init-and-in-every-action).

## Known gaps

This is the list of behaviours that are weaker or stricter than you may expect. "By design" means that no change is planned. "Not built yet" means that gonnect could do better.

**Silent.** The test passes, or the generator writes code, and at most a note tells you.

- [Two arguments of one Go type can be swapped](#known-gap-arguments-of-one-go-type), by design.
- [Two record types with the same fields become one Go type](#known-gap-records-with-the-same-fields), not built yet.
- [A `val` is not checked](#6-declare-an-invariant-if-a-run-has-to-check-it), by design.
- [Some invariants of imported modules are not checked](#known-gap-invariants-of-imported-modules), not built yet.
- [A result that is not in the state is not compared](#the-result-of-the-last-call), by design.
- [A skipped variable hides differences](#known-gap-a-skipped-variable-hides-differences), except from an invariant or an observation. By design.
- [A path inside an action may never run](#known-gap-a-path-inside-an-action-that-no-trace-takes), unless you declare an observation for it. By design.
- [The trace of an observation ends at the first state that satisfies it](#known-gap-an-observation-is-tested-in-one-trace), by design.
- [The action variable can lack an argument](#known-gap-an-argument-that-the-action-variable-lacks), not built yet.
- [`RunTest` checks no invariants, and does not report actions that it never called](#runtest-checks-less-than-run), not built yet.
- [A `State()` that leaves something out hides bugs](#a-state-that-leaves-something-out), by design.
- [A driver keeps the method of a removed action](#a-method-without-an-action), by design.
- [`go test` can show an old pass](#a-cached-pass), by design.
- [Without generated code, a map with pointers as keys hides duplicate keys](#fallback-register-the-actions-by-hand), not built yet.
- [Two specs can write the same file](#two-specs-with-one-output), not built yet.
- [Changed flags outside of `go generate`, and old packages, go unnoticed](#stale-generated-code), not built yet.
- [An unsupported version of quint only gives a warning](#another-version-of-quint), by design.

**Wrong blame.** The test fails, but the message points at the wrong cause.

- [A saved trace of an older spec fails as a divergence](#a-saved-trace-of-an-older-spec), not built yet.
- [A failure of the environment is saved as a trace](#a-failure-of-the-environment), not built yet.
- [Two specs with the same `TraceDir` share their saved traces](#two-specs-with-one-trace-directory), by design.
- [A constant in `init` does not reach the driver](#known-gap-a-constant-in-init), not built yet.
- [A rare action can be missed by chance](#known-gap-a-rare-action-can-be-missed), by design.
- [A rare observation can be missed by chance](#known-gap-a-rare-observation-can-be-missed), by design.

**Loud.** You get an error or a note that names the cause.

- [Guards that exclude each other: picks of one name](#known-gap-picks-of-one-name-under-guards-that-exclude-each-other), by design.
- [Guards that exclude each other: ambiguous calls](#known-gap-ambiguous-calls-under-guards-that-exclude-each-other), by design.
- [An unchanged variable beside the action is rejected](#known-gap-an-unchanged-variable-beside-the-action), by design.
- [A variant that is a pick is rejected as the recorded action](#known-gap-a-variant-that-is-a-pick), by design.
- [Exported and nested instances](#instances-inside-other-modules), by design.
- [Observations of a module imported under a qualifier](#observations-of-imported-modules), by design.
- [Specs built on Choreo](#known-gap-specs-built-on-choreo), not built yet.
- [Variables with generic types](#known-gap-variables-with-generic-types), not built yet.
- [Composite map keys](#known-gap-maps-with-sets-lists-maps-or-options-as-keys), not built yet.
- [Integers beyond int64](#known-gap-integers-beyond-int64), not built yet.
- [Variables that no action touches](#known-gap-variables-that-no-action-touches), by design.
- [A variable that only some steps assign](#known-gap-a-variable-that-only-some-steps-assign), by design.
- [A duplicate in a set that `State()` returns](#a-duplicate-in-a-set), by design.
- [A `run` that ends in `.fail()`](#a-run-that-ends-in-fail), by design.
- [A driver that calls `t.Parallel`](#a-driver-that-calls-tparallel), by design.
- [Test binaries that moved](#a-test-binary-that-moved), by design.
- [Crashes lose the trace](#a-crash-loses-the-trace), by design.
- [Traces are not minimised](#no-minimisation-and-one-failure-for-each-run), not built yet.
- [`AllowUnexercised` is all or nothing](#allowunexercised-is-all-or-nothing), not built yet.

## 1. Pass only `nondet` picks to actions

**Every argument of an action that `step` reaches must be the name of a `nondet` pick.** Quint records picks, not arguments. A constant or a value computed from the state would be missing from the trace, so the driver method could not receive it.

Don't:

```quint
action deposit(account: Account, amount: int): bool =
  balance' = balance.setBy(account, b => b + amount)

action step = any {
  { nondet account = ACCOUNTS.oneOf() deposit(account, 10) },
  { nondet account = ACCOUNTS.oneOf() deposit(account, balance.get(account) + 1) },
}
```

```text
gonnect-gen: bank.qnt:12:58: action deposit, parameter amount: 10 is not a nondet pick, so its value would be missing from the traces.
  Bind it with a nondet over a singleton set and pass that:
    nondet amount = Set(10).oneOf()
bank.qnt:13:58: action deposit, parameter amount: balance.get(account) + 1 is not a nondet pick, so its value would be missing from the traces.
  Bind it with a nondet over a singleton set and pass that:
    nondet amount = Set(balance.get(account) + 1).oneOf()
```

Do: choose the value from a set with one element. The behaviour of the spec stays the same.

```quint
action step = any {
  {
    nondet account = ACCOUNTS.oneOf()
    nondet amount = Set(10).oneOf()
    deposit(account, amount)
  },
  {
    nondet account = ACCOUNTS.oneOf()
    nondet amount = Set(balance.get(account) + 1).oneOf()
    deposit(account, amount)
  },
}
```

```go
Deposit(ctx context.Context, account Account, amount int) error
```

### Pass every pick that changes the state

**If an action has parameters, pass it every pick that the step uses to change the state.** The method gets the parameters of the action and the picks of its body. It does not get other picks that the step made before the call.

Don't:

```quint
action deposit(amount: int): bool = balance' = balance + amount
action step = any {
  {
    nondet amount = 1.to(9).oneOf()
    nondet fee = 1.to(3).oneOf()
    all { deposit(amount), fees' = fees + fee }
  },
}
```

```text
gonnect-gen: bank.qnt:10:30: traces call this step deposit, but the assignment to fees changes the state outside of action deposit, so the driver would not hear of it.
  Let the branch call one named action that makes all changes of the step, and pass it the picks that they use
```

Do:

```quint
action deposit(amount: int, fee: int): bool = all { balance' = balance + amount, fees' = fees + fee }
action step = any {
  {
    nondet amount = 1.to(9).oneOf()
    nondet fee = 1.to(3).oneOf()
    deposit(amount, fee)
  },
}
```

```go
Deposit(ctx context.Context, amount int, fee int) error
```

A pick that only decides whether the step happens is harmless. The generator accepts it, and the driver does not get it:

```quint
{
  nondet amount = 1.to(9).oneOf()
  nondet online = Set(true, false).oneOf()
  all { online, deposit(amount) }
},
```

```go
Deposit(ctx context.Context, amount int) error
```

### Define actions in a module, not inside a step

**An action must not be defined inside another definition.** It could use a pick from around it without a parameter, and the driver would not get that value.

Don't:

```quint
nondet amount = 1.to(9).oneOf()
nondet fee = 1.to(3).oneOf()
action pay(sum: int): bool = balance' = balance - sum - fee
pay(amount)
```

```text
gonnect-gen: bank.qnt:8:14: action pay is defined inside another definition, so it can use values that its driver method does not receive.
  Define it in the module, and pass it those values as parameters
```

Do:

```quint
action pay(sum: int, fee: int): bool = balance' = balance - sum - fee
```

```quint
nondet amount = 1.to(9).oneOf()
nondet fee = 1.to(3).oneOf()
pay(amount, fee)
```

### Do not make picks inside conditions

**Bind each pick in an action, not in a `def`, a condition or the value of an assignment.** Quint evaluates only the parts of a condition that it needs. The generator cannot tell in which steps the pick exists.

Don't:

```quint
def approved = { nondet score = 1.to(9).oneOf() score > 3 }
action lend = all { approved, balance' = balance - 1 }
```

```text
gonnect-gen: bank.qnt:4:27: the nondet pick score is made inside a condition or a value, where gonnect-gen cannot tell which steps make it.
  Bind score in the action itself, before the expression that uses it
```

Do:

```quint
def approved(score: int): bool = score > 3
action lend = {
  nondet score = 1.to(9).oneOf()
  all { approved(score), balance' = balance - 1 }
}
```

```go
Lend(ctx context.Context, score int) error
```

### Use the same picks in the same way

**If two calls of an action make picks with the same names, pass them to the same parameters.** Otherwise the trace does not tell which call the step made.

Don't:

```quint
action step = any {
  { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(a, b) },
  { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(b, a) },
}
```

```text
gonnect-gen: bank.qnt:12:72 and bank.qnt:13:72: these two calls of action transfer make the same picks {a, b} but use them differently, so a trace does not tell which call a step made.
  Rename a nondet in one of them
```

Do:

```quint
action step = any {
  { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(a, b) },
  { nondet c = ACCOUNTS.oneOf() nondet d = ACCOUNTS.oneOf() transfer(d, c) },
}
```

### Known gap: ambiguous calls under guards that exclude each other

The generator does not evaluate conditions. It also rejects two calls as ambiguous if their guards can never both be true, although the state then tells which call the step made. This is by design. Rename one pick.

Don't:

```quint
all { open, { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(a, b) } },
all { not(open), { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(b, a) } },
```

```text
gonnect-gen: bank.qnt:11:84 and bank.qnt:12:89: these two calls of action transfer make the same picks {a, b} but use them differently, so a trace does not tell which call a step made.
  Rename a nondet in one of them
```

Do:

```quint
all { open, { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(a, b) } },
all { not(open), { nondet a = ACCOUNTS.oneOf() nondet c = ACCOUNTS.oneOf() transfer(c, a) } },
```

### Do not pass operators from `step`

**Move a call with an operator argument into an action without parameters.** A trace records values, and an operator is not a value.

Don't:

```quint
action withLimit(limit: int, act: int => bool): bool = all { n < limit, act(limit) }

action step = any {
  { nondet limit = Set(5).oneOf() withLimit(limit, add) },
  { nondet limit = Set(6).oneOf() withLimit(limit, x => n' = n + x) },
}
```

```text
gonnect-gen: retry.qnt:9:54: action withLimit, parameter act: x => n' = n + x is an operator, not a value that a trace can record.
  Move this call into an action without parameters
```

Do:

```quint
action addOnce = { nondet limit = Set(5).oneOf() withLimit(limit, add) }
action addInline = { nondet limit = Set(6).oneOf() withLimit(limit, x => n' = n + x) }

action step = any { addOnce, addInline }
```

```go
AddOnce(ctx context.Context, limit int) error
AddInline(ctx context.Context, limit int) error
```

If the action is itself passed as an operator, and the receiver never calls it, the message is different:

```quint
action add(by: int): bool = n' = n + by
action guarded(act: int => bool): bool = n' = n + 1
action step = any { { nondet a = 1.to(2).oneOf() guarded(add) } }
```

```text
gonnect-gen: counter.qnt:4:10: action add is passed as an operator and never called with arguments that gonnect-gen can follow; call it directly
```

## 2. Give each pick of a step its own name

**One step must not make two picks with the same name.** Quint records one value per name, so the other value would be lost. Two branches of `any` may share a name, because a step takes only one of them.

### Nested bindings

Don't:

```quint
action addFee(base: int): bool = {
  nondet amount = 1.to(3).oneOf()
  total' = total + base + amount
}
action step = any {
  { nondet amount = Set(10, 20).oneOf() addFee(amount) },
}
```

```text
gonnect-gen: bank.qnt:9:14 and bank.qnt:5:12: one step can make both of these nondet picks called amount, and quint records only one of them.
  Rename one of the two bindings
```

Do:

```quint
action addFee(base: int): bool = {
  nondet fee = 1.to(3).oneOf()
  total' = total + base + fee
}
action step = any {
  { nondet amount = Set(10, 20).oneOf() addFee(amount) },
}
```

```go
AddFee(ctx context.Context, base int, fee int) error
```

A pick must not have the name of a parameter of its action either, because both become parameters of the method:

```quint
action deposit(amount: int): bool = {
  nondet amount = 1.to(3).oneOf()
  total' = total + amount
}
action step = any { { nondet n = 1.to(3).oneOf() deposit(n) } }
```

```text
gonnect-gen: bank.qnt:5:12: action deposit has both a parameter and a pick called amount; rename one of them
```

### Bindings side by side in `all`

Don't:

```quint
action payBoth = all {
  { nondet amount = 1.to(9).oneOf() ann' = ann + amount },
  { nondet amount = 1.to(9).oneOf() bob' = bob + amount },
}
```

```text
gonnect-gen: bank.qnt:6:14 and bank.qnt:7:14: one step can make both of these nondet picks called amount, and quint records only one of them.
  Rename one of the two bindings
```

Do:

```quint
action payBoth = all {
  { nondet toAnn = 1.to(9).oneOf() ann' = ann + toAnn },
  { nondet toBob = 1.to(9).oneOf() bob' = bob + toBob },
}
```

```go
PayBoth(ctx context.Context, picks PayBothPicks) error
```

### Known gap: picks of one name under guards that exclude each other

**The generator does not evaluate conditions.** It also rejects two picks of one name when their guards can never both be true. The spec below loses nothing, and the generator still rejects it. This is by design. Rename one of the picks.

Don't:

```quint
action pay = all {
  open' = not(open),
  if (open) { nondet amount = 1.to(9).oneOf() ann' = ann + amount } else ann' = ann,
  if (open) bob' = bob else { nondet amount = 1.to(9).oneOf() bob' = bob + amount },
}
```

```text
gonnect-gen: bank.qnt:8:24 and bank.qnt:9:40: one step can make both of these nondet picks called amount, and quint records only one of them.
  Rename one of the two bindings
```

Do:

```quint
action pay = all {
  open' = not(open),
  if (open) { nondet toAnn = 1.to(9).oneOf() ann' = ann + toAnn } else ann' = ann,
  if (open) bob' = bob else { nondet toBob = 1.to(9).oneOf() bob' = bob + toBob },
}
```

Both picks arrive as pointers in `PayPicks`. A pick that only some paths make is a pointer, and it is nil if the step did not make it.

### One binding that a step runs twice

Don't let a step call an action twice if the action makes a pick. Here the action comes from two instances of a module:

```quint
action grow = { nondet by = 1.to(3).oneOf() n' = n + by }
```

```quint
action growBoth = all { left::grow, right::grow }
```

```text
gonnect-gen: counter.qnt:5:26: one step can make the nondet pick by twice, and quint records only one of the values.
  Give each use a nondet binding with a name of its own
```

Do: make the action take a parameter, and make the picks in the caller.

```quint
action grow(by: int): bool = n' = n + by
```

```quint
action growBoth = {
  nondet byLeft = 1.to(3).oneOf()
  nondet byRight = 1.to(3).oneOf()
  all { left::grow(byLeft), right::grow(byRight) }
}
```

### One name with two types

Paths of one action may share a pick name only if the pick has the same type on each path.

Don't:

```quint
action adjust =
  if (total > 3) { nondet by = 1.to(3).oneOf() total' = total - by }
  else { nondet by = Set("small", "large").oneOf() total' = total + if (by == "small") 1 else 2 }
```

```text
gonnect-gen: action adjust: pick by has a different type on different paths; rename one of them
```

## 3. Give parameters of the same kind distinct alias types

**Declare an alias for each kind of `str`, `int` or `bool` value, and annotate the parameters with it.** Go compares the types of parameters, not their names. If two parameters have the same type, a driver that swaps them compiles.

Don't:

```quint
action acquire(p: str, k: str): bool = all {
  not(owner.keys().contains(k)),
  owner' = owner.put(k, p),
}
```

The generator accepts this spec and prints a note:

```text
gonnect-gen: note: locks.qnt: action acquire: p and k are both string, so a driver that swaps them compiles; if they are int, str or bool, give each a type alias
```

```go
Acquire(ctx context.Context, p string, k string) error
```

Do:

```quint
type Proc = str
type Key = str
```

```quint
action acquire(p: Proc, k: Key): bool = all {
  not(owner.keys().contains(k)),
  owner' = owner.put(k, p),
}
```

```go
Acquire(ctx context.Context, p Proc, k Key) error
```

A driver that swaps the two no longer compiles:

```text
locks_test.go:13:48: cannot use &driver{} (value of type *driver) as locksmbttest.Driver value in return statement: *driver does not implement locksmbttest.Driver (wrong type for method Acquire)
		have Acquire(context.Context, locksmbttest.Key, locksmbttest.Proc) error
		want Acquire(context.Context, locksmbttest.Proc, locksmbttest.Key) error
```

### Known gap: arguments of one Go type

If you do not declare the aliases, the note above is all that you get. A driver that swaps the two arguments compiles. The replay finds the swap only if it changes a checked variable. This is by design, because Go does not compare the names of parameters. Declare the aliases.

### Picks of an action without parameters

An action without parameters gives its picks to the method. If two of them share a Go type, the method gets a struct:

```quint
action send = {
  nondet payer = Set("ann", "bob").oneOf()
  nondet payee = Set("ann", "bob").oneOf()
  balance' = balance.setBy(payer, b => b - 1).setBy(payee, b => b + 1)
}
```

```text
gonnect-gen: note: bank.qnt: action send: payer and payee are both string; the driver gets them as fields of SendPicks
```

```go
Send(ctx context.Context, picks SendPicks) error
```

To get two parameters instead, annotate the bindings with aliases:

```quint
nondet payer: Payer = Set("ann", "bob").oneOf()
nondet payee: Payee = Set("ann", "bob").oneOf()
```

```go
Send(ctx context.Context, payer Payer, payee Payee) error
```

### Known gap: records with the same fields

Two names for the same record type do not help. Quint compares records by their fields, and the generator gives both names one Go type:

```quint
type Point = { x: int, y: int }
type Offset = { x: int, y: int }
```

```quint
action jump(base: Point, by: Offset): bool = at' = { x: base.x + by.x, y: base.y + by.y }
```

```text
gonnect-gen: note: grid.qnt: action jump: base and by are both Point, so a driver that swaps them compiles; if they are int, str or bool, give each a type alias
```

A driver that swaps `base` and `by` compiles, and the advice about aliases in the note does not help here. The Go type has the right fields, but its name can mislead: here an offset is called `Point`. A second Go type is not built yet. Give the records different field names, such as `dx` and `dy` for the offset.

## 4. Call one named action in each branch of `any`

**Each branch of `any` must call one named action, and that action must make every change of the step.** Quint records the name of the first action that the chosen branch calls. A branch that only assigns variables has no name, so the driver has no method for it. The rule also applies to an `any` inside another action.

Don't:

```quint
action step = any {
  n' = n + 1,
  reset,
}
```

```text
gonnect-gen: counter.qnt:6:5: this branch of `any` in action step calls no named action, so its steps would be anonymous in traces; move it to an action of its own
```

Do:

```quint
action increment = n' = n + 1
action reset = n' = 0
action step = any {
  increment,
  reset,
}
```

```go
Increment(ctx context.Context) error
Reset(ctx context.Context) error
```

### Do not combine several actions in a branch

Don't:

```quint
action step = any {
  all { audit, increment },
  all { audit, reset },
}
```

Traces call both branches `audit`, so the driver could not tell which one the spec took:

```text
gonnect-gen: counter.qnt:9:18: traces call this step audit, but action increment changes the state outside of action audit, so the driver would not hear of it.
  Let the branch call one named action that makes all changes of the step, and pass it the picks that they use
counter.qnt:10:18: traces call this step audit, but action reset changes the state outside of action audit, so the driver would not hear of it.
  Let the branch call one named action that makes all changes of the step, and pass it the picks that they use
```

Do: give each branch one action, and call the shared action inside it.

```quint
action increment = all { n' = n + 1, audit }
action reset = all { n' = 0, audit }
action step = any {
  increment,
  reset,
}
```

### Do not assign variables beside the action

Don't:

```quint
action increment = n' = n + 1
action step = any { all { increment, turns' = turns + 1 } }
```

```text
gonnect-gen: counter.qnt:6:40: traces call this step increment, but the assignment to turns changes the state outside of action increment, so the driver would not hear of it.
  Let the branch call one named action that makes all changes of the step, and pass it the picks that they use
```

Do:

```quint
action increment = all { n' = n + 1, turns' = turns + 1 }
action step = any { increment }
```

### Known gap: an unchanged variable beside the action

An assignment such as `m' = m` changes nothing, and the driver would lose nothing. The generator rejects it too, because one rule for all assignments is easier to check. This is by design. Move the assignment into the action.

```quint
action step = any { all { increment, m' = m }, all { increment, m' = m + 1 } }
```

```text
gonnect-gen: counter.qnt:6:40: traces call this step increment, but the assignment to m changes the state outside of action increment, so the driver would not hear of it.
```

### Write guards as `val` or `def`

Guards may stand beside the action. A guard must not be an `action` itself, because it would give the step its name.

Don't:

```quint
action belowLimit = n < 5
action increment = n' = n + 1
action step = any { all { belowLimit, increment } }
```

```text
gonnect-gen: counter.qnt:6:41: traces call this step belowLimit, which changes nothing, and do not mention action increment.
  Declare belowLimit with `val` or `def`, so that it does not give the step its name
```

Do:

```quint
val belowLimit = n < 5
action increment = n' = n + 1
action step = any { all { belowLimit, increment } }
```

```go
Increment(ctx context.Context) error
```

The same holds for an action inside a condition:

```quint
action increment = all { n > 9 or belowLimit, n' = n + 1 }
```

```text
gonnect-gen: counter.qnt:5:37: action belowLimit is used inside a condition or a value, where gonnect-gen cannot tell which steps run it.
  If it only checks something, declare it with `val` or `def`; if it changes the state, declare the operator around it with `action`
```

### Make `step` an `any`

Quint keeps the name `step` until it meets an `any`. Without one, `step` is the only action of the trace.

Don't:

```quint
action change = if (n > 3) n' = 0 else n' = n + 1
action step = if (n > 3) n' = 0 else change
```

```text
gonnect-gen: counter.qnt:5:17: step chooses here without `any`, so traces record the name step for every alternative, and the driver could not tell them apart.
  Make each alternative a named action that contains its own condition, and list them: action step = any { first, second }
```

Do: put the condition into the actions.

```quint
action reset = all { n > 3, n' = 0 }
action change = all { n <= 3, n' = n + 1 }
action step = any { reset, change }
```

```go
Reset(ctx context.Context) error
Change(ctx context.Context) error
```

A spec with one action needs the `any` too.

Don't:

```quint
action increment = n' = n + 1
action step = increment
```

```text
gonnect-gen: counter.qnt:5:17: step calls action increment without `any`, so traces record the name step, and the driver would get no method for increment.
  Put the call, with its picks, into a branch: action step = any { increment }
```

Do:

```quint
action increment = n' = n + 1
action step = any { increment }
```

One other form is accepted. If `step` assigns the variables itself, calls no action and has no alternatives, then `step` is the action. The driver gets one method with all of its picks:

```quint
action step = { nondet by = 1.to(3).oneOf() n' = n + by }
```

```go
Step(ctx context.Context, by int) error
```

The rules for branches of `any` also apply to `init`. An `init` without `any` may call other actions and choose with `if`. Its method is `Init`.

### Do not use `then` in `step`

`then` makes two steps out of one branch. The same holds for `reps`, `expect`, `fail` and a call of a `run`.

Don't:

```quint
action step = any { increment.then(double) }
```

```text
gonnect-gen: counter.qnt:6:23: `then` belongs in a `run`: a branch of `any` has to make exactly one step, with one action.
  Give each action a branch of its own, and test the sequence in a `run` definition
```

Do: make each action a branch of `any`. Use `then` only in a `run`.

## 5. Choose names that work in Go

The method of an action is its name without `_` and `:`. The first letter, and each letter after a removed character, becomes a capital. So `insertCoin` gives `InsertCoin`, and `north_deposit` gives `NorthDeposit`. An action of an imported module has no prefix, because quint does not record one. For example, `cart::add` gives `Add`.

### Two actions with one method

Don't:

```quint
action add_one = n' = n + 1
action addOne = n' = n + 1
```

```text
gonnect-gen: counter.qnt:4:10 and counter.qnt:5:10: actions add_one and addOne both need the Driver method AddOne; rename one of them
```

Names that differ only in the case of the first letter, such as `foo` and `Foo`, clash in the same way. Rename one of the actions.

### An action with a reserved name

The generated file declares `State`, `Driver`, `Run` and, with `-action-var`, `RunTest`.

Don't:

```quint
action state = n' = n + 1
action run_ = n' = n + 2
```

```text
gonnect-gen: counter.qnt:4:10: action state needs the Driver method State, but the generated file already declares State; rename the action
counter.qnt:5:10: action run_ needs the Driver method Run, but the generated file already declares Run; rename the action
```

A type with a reserved name is not an error. `type State = Low | High` becomes `SpecState` in Go.

### An action with the name of a type

Don't:

```quint
type Job = { id: int }
var jobs: Set[Job]
action init = jobs' = Set()
action job = { nondet id = 1.to(3).oneOf() jobs' = jobs.union(Set({ id: id })) }
```

```text
gonnect-gen: queue.qnt:5:10: action job needs the Driver method Job, but the generated file already declares Job; rename the action
```

Do: name the action with a verb.

```quint
action submit = { nondet id = 1.to(3).oneOf() jobs' = jobs.union(Set({ id: id })) }
```

```go
Submit(ctx context.Context, id int) error
```

### Other names that the generator rejects

| In the spec | Message |
|---|---|
| Action `_1` | `counter.qnt:4:10: action _1 has no Go counterpart; rename it` |
| Record field `_1x` in type `Msg` | `counter.qnt:3:3: state variable n: Msg: "_1x" has no Go counterpart; rename it in the spec` |
| Variables `last_value` and `lastValue` | `counter.qnt:2:3 and counter.qnt:3:3: state variables last_value and lastValue both need the State field LastValue; rename one of them, or the qualifier of an import` |
| Record `r` with fields `a_b` and `aB` | `counter.qnt:2:3: state variable r: R: two fields map to the Go name AB` |
| Types `Foo_Bar`, `FooBar` and `Foo_bar` | `counter.qnt:8:3: state variable c: two spec names map to the Go name SpecFooBar; rename one of them` |

If only two types clash, the second one gets the prefix `Spec`, without a message.

### The names of the file, the module, `init` and `step`

Give the main module the name of its file, and call its actions `init` and `step`. Otherwise use the flags.

| Spec | Message | Flag |
|---|---|---|
| `my-counter.qnt` with `module counter` | `my-counter.qnt has no module my-counter; pass -main` | `-main counter` |
| No action `step` | `module counter has no action step; define it there, or import it from the module that defines it` | `-step <name>`, and `-init <name>` for `init` |
| `2pc.qnt` | `"2pcmbttest" is not a valid Go package name; choose one with -package` | `-package twopcmbttest` |
| `counter+.qnt` | `the spec name "counter+" contains '+', so it gives no Go package name; rename the spec or set -out` | `-out countermbttest/counter_gonnect.go` |
| `_.qnt` | `the spec name "_" has no letters, so it gives no Go package name; rename the spec or set -out` | The same |

## 6. Declare an `invariant` if a run has to check it

**A run checks a definition declared with `invariant`. It ignores a plain `val`.** A violated invariant is a mistake in the spec, whatever the implementation does.

This spec declares an invariant, and `add` does not respect it:

```quint
action add = { nondet amount = 1.to(3).oneOf() total' = total + amount }
action step = any { add }

invariant withinLimit = total <= 5
```

```text
SPEC INVARIANT VIOLATED: withinLimit
The spec breaks its own invariant, whatever the implementation does. Fix the spec first.
seed 0x1, quint 0.35.0
Replay goes on without the invariant, to report the failures of the implementation as well.
```

The test fails, even if the driver matches the spec on every step. The run then generates traces again with the same seed, without the invariant, and replays them.

If you write `val withinLimit` instead, the same test passes and says nothing about the limit:

```quint
val withinLimit = total <= 5
```

Do: fix the action, and keep the `invariant`.

```quint
action add = {
  nondet amount = 1.to(3).oneOf()
  all { total + amount <= 5, total' = total + amount }
}
```

Use `val` for a property that you check elsewhere, or that is expected to be false in some states.

`RunTest` checks no invariants. [Use `expect`](#runtest-checks-less-than-run) there.

### Known gap: invariants of imported modules

A run checks the invariants that plain `quint run` checks. These are the ones that the main module declares, and the ones that it imports under their bare name, as in `import stock.* from "./stock"`. Quint ignores the invariants of `import stock as s from "./stock"`, and any invariant whose name contains `::`. The generator does not print a note about them yet. Do: declare them in the main module.

```quint
invariant inStock = s::inStock
```

`mongolock.qnt` declares the property that the lock is for:

```quint
/// No two processes hold an unexpired lease on the same key.
invariant mutex = KEYS.forall(k =>
  handles.filter(h => h.key == k and h.expiresAt > now).map(h => h.proc).size() <= 1
)
```

Write down what a correct implementation does, not what your implementation does. If the spec copies a bug, the replay passes. The [example](../examples/mongolock/README.md) shows a lock with a bug, the spec that it breaks, and the trace that proves it.

## 7. Store what the driver must remember in the state

**If the implementation returns a value, holds on to it or depends on it, add a variable for it.** The test compares only state variables. The driver receives only picks. Anything else is invisible to both.

### The result of the last call

Take a lock with a bug: it reports success although another process holds the key.

Don't:

```quint
var owner: Key -> Proc

action init = owner' = Map()

action acquire(p: Proc, k: Key): bool =
  owner' = if (owner.keys().contains(k)) owner else owner.put(k, p)
```

The driver sees the wrong result and has nowhere to put it. The generator prints nothing, and the test passes.

Do:

```quint
type Result = NoResult | Acquired | Busy

var owner: Key -> Proc
/// What the last call returned to its caller.
var lastResult: Result

action init = all { owner' = Map(), lastResult' = NoResult }

action acquire(p: Proc, k: Key): bool =
  if (owner.keys().contains(k)) all { lastResult' = Busy, owner' = owner }
  else all { lastResult' = Acquired, owner' = owner.put(k, p) }
```

The driver stores the result of each call, and returns it from `State`. The same bug now fails the test:

```text
replay.go:76: step 2, acquire: states diverge
    lastResult
      spec: Busy
      impl: Acquired
    after these steps:
      0. init()
      1. acquire(p: b, k: k1)
      2. acquire(p: a, k: k1)
```

### Handles that earlier actions returned

If an action needs a value that an earlier action returned, keep the open handles in the state and pick from them. Otherwise the spec makes calls for which the driver has no handle.

Don't:

```quint
action release(p: Proc, k: Key): bool =
  owner' = owner.keys().filter(o => not(o == k and owner.get(o) == p)).mapBy(o => owner.get(o))

action step = any {
  { nondet p = Set("a", "b").oneOf() nondet k = Set("k1").oneOf() acquire(p, k) },
  { nondet p = Set("a", "b").oneOf() nondet k = Set("k1").oneOf() release(p, k) },
}
```

The spec allows a release by a process that never acquired the key. The driver has no lease for that process, and returns an error:

```text
replay.go:76: step 1, release: driver method failed: b holds no lease on k1
    after these steps:
      0. init()
      1. release(p: b, k: k1)
```

Do:

```quint
type Handle = { proc: Proc, key: Key }

/// Handles that processes have not released yet.
var handles: Set[Handle]
```

```quint
action release(h: Handle): bool = handles' = handles.exclude(Set(h))

action step = any {
  { nondet p = Set("a", "b").oneOf() nondet k = Set("k1").oneOf() acquire(p, k) },
  all {
    handles.size() > 0,
    { nondet h = handles.oneOf() release(h) },
  },
}
```

```go
Release(ctx context.Context, h Handle) error
```

The handle in the spec only identifies the real one. The driver of `examples/mongolock` keeps a map from process and key to `*mongolock.Lease`, and looks up the lease in `Release`.

### A clock

If the implementation depends on time, model the clock and an action that advances it. The driver then controls the clock of the implementation.

Don't let something expire without a cause:

```quint
action expire(k: Key): bool = live' = live.exclude(Set(k))

action step = any {
  { nondet k = Set("k1", "k2").oneOf() acquire(k) },
  { nondet k = live.oneOf() expire(k) },
}
```

The generator accepts this spec, but the implementation has no call that expires one lease. With an `Expire` method that does nothing, the test fails:

```text
replay.go:76: step 3, expire: states diverge
    live
      only in impl: k2
    after these steps:
      0. init()
      1. acquire(k: k2)
      2. acquire(k: k1)
      3. expire(k: k2)
```

Do:

```quint
/// The shared clock.
var now: int
var expiresAt: Key -> int
```

```quint
action tick = all { now' = now + 1, expiresAt' = expiresAt }

action step = any {
  { nondet k = Set("k1", "k2").oneOf() acquire(k) },
  tick,
}
```

```go
Tick(ctx context.Context) error
```

The implementation must accept a clock from the outside. In `examples/mongolock`, the driver passes `func() time.Time { return toTime(d.now) }` to the constructor of the lock, and `Tick` increments `d.now`.

### Known gap: a constant in `init`

`Init` gets the picks of `init`, not the state after it. If `init` sets a variable to a constant, the driver has to repeat the constant. If the two differ, the test blames the implementation. This is not built yet.

Don't:

```quint
action init = n' = 5
```

```text
replay.go:76: step 0, init: states diverge
    n
      spec: 5
      impl: 0
```

Do: choose the value from a set with one element.

```quint
action init = { nondet start = Set(5).oneOf() n' = start }
```

```go
Init(ctx context.Context, start int) error
```

## 8. Skip only what the implementation cannot observe

**If a variable exists only for the spec, leave it out with `-skip`.** `examples/turnstile` remembers who is inside, to state a property. The turnstile itself does not know.

```quint
var locked: bool
var inside: Set[Visitor]
```

```go
//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec turnstile.qnt -skip inside
```

`State` then has no field `Inside`, and the header of the generated file says what is not checked:

```go
// Checked: locked. Not checked: inside.
```

### Do not skip what an invariant or an observation reads

Quint evaluates invariants and observations on the state of the spec. They say something about your implementation only because the test compares the two states. For a skipped variable it does not, so the generator rejects this spec with `-skip inside`:

```quint
invariant fewInside = inside.size() <= 4
```

```text
gonnect-gen: turnstile.qnt:25:13: invariant fewInside reads inside, which -skip leaves out of State, so the test would not hold the implementation to it.
  Take inside out of -skip, or remove or rewrite the invariant
```

It also counts variables that the declaration reads through a `val` or a `def`. If the property concerns only the spec, declare it with `val`, and check it with `quint run --invariant`. A run does not check a `val`, so a `val` may read a skipped variable. The same goes for the [invariants](#known-gap-invariants-of-imported-modules) and [observations](#observations-of-imported-modules) of imported modules that a run ignores.

### Known gap: a skipped variable hides differences

If no invariant or observation reads a skipped variable, the test does not see a difference in it, unless the difference later changes a checked variable. If you generate the lock spec of rule 7 with `-skip lastResult`, the test passes again in spite of the bug. This is by design. Do not skip a variable because it is inconvenient to read. Track it in the driver.

`-skip` takes a comma-separated list. It rejects a name that is not a variable, and a list that leaves nothing to check:

```text
gonnect-gen: -skip: "result" is not a state variable that can be skipped; valid names: owner, lastResult
```

```text
gonnect-gen: -skip leaves no state variable to check
```

A list with spaces needs quotes, as in `-skip "owner, lastResult"`. Without them, the second name is an argument of its own:

```text
gonnect-gen: unexpected argument "lastResult"; name one spec with -spec, and quote a -skip list that contains spaces
```

For a variable of an instance, use the qualified name, such as `-skip south::balance`.

## 9. Wrap the actions of instantiated modules

State may be in imported modules. Each kind of import below works. Only an instance, an import that sets constants, adds a prefix to the names of its variables. The names come from a spec with the main module `shapes`:

| Import | Variable in traces | Field of `State` |
|---|---|---|
| `import plain.* from "./plain"` | `total` | `Total` |
| `import plain as p from "./plain"` | `total` | `Total` |
| `import limited(LIMIT = 10) as north from "./limited"` | `shapes::north::balance` | `NorthBalance` |
| `import limited(LIMIT = 20).* from "./limited"` | `shapes::limited::balance` | `LimitedBalance` |
| `mid` contains `import limited(LIMIT = 5) as x from "./limited"` | `mid::x::balance` | `MidXBalance` |

Actions never get a prefix. Quint records `deposit` for `north::deposit`.

### One action of two instances

**Give each instance an action of its own in the main module.**

Don't:

```quint
import account(LIMIT = 10) as north from "./account"
import account(LIMIT = 20) as south from "./account"
```

```quint
action step = any {
  { nondet amount = 1.to(3).oneOf() all { north::deposit(amount), south::keep } },
  { nondet amount = 1.to(3).oneOf() all { south::deposit(amount), north::keep } },
}
```

```text
gonnect-gen: bank.qnt:8:45 and bank.qnt:9:45: these calls of action deposit go to different instances of its module, and traces call both of them deposit.
  Give each instance an action of its own in the main module, and let step call that:
    action north_deposit(amount) = north::deposit(amount)
```

Do:

```quint
action north_deposit(amount) = all { north::deposit(amount), south::keep }
action south_deposit(amount) = all { south::deposit(amount), north::keep }

action step = any {
  { nondet amount = 1.to(3).oneOf() north_deposit(amount) },
  { nondet amount = 1.to(3).oneOf() south_deposit(amount) },
}
```

```go
NorthDeposit(ctx context.Context, amount int) error
SouthDeposit(ctx context.Context, amount int) error
```

### One action name in two modules

Don't:

```quint
action step = any {
  all { cart::add, stock::keep },
  all { stock::add, cart::keep },
}
```

```text
gonnect-gen: cart.qnt:5:10 and stock.qnt:5:10: these are two different actions, but traces call both of them add; rename one of them
```

Do: give each branch an action of its own in the main module.

```quint
action addToCart = all { cart::add, stock::keep }
action addToStock = all { stock::add, cart::keep }
action step = any { addToCart, addToStock }
```

```go
AddToCart(ctx context.Context) error
AddToStock(ctx context.Context) error
```

Renaming alone is not enough here: each branch still combines two actions, which [rule 4](#do-not-combine-several-actions-in-a-branch) forbids.

### One variable name in two modules

Without constants, variables have no prefix, so two modules must not use the same name. If both `cart` and `stock` declare `var items: int`, and one step assigns both, quint itself rejects the spec:

```text
gonnect-gen: quint typecheck shop.qnt: exit status 1
[QNT202] Multiple updates of variable items
[QNT202] Multiple updates of variable items
```

If no step assigns both, the generator rejects it:

```text
gonnect-gen: cart.qnt:2:3 and stock.qnt:2:3: traces call both of these variables items; rename one of them
```

### Instances inside other modules

**Instantiate a module in the module that uses it.** Do not export an instance:

```quint
module setup {
  import account(LIMIT = 10) as b from "./account"
  export b
}
```

```text
gonnect-gen: bank.qnt:3:23: open reaches this module through an `export` of an instance of module account, and quint loses the constants of an exported instance.
  Instantiate account in the module that uses it
```

Do not instantiate a module twice if it contains an instance itself:

```quint
import branch(SIZE = 10) as north from "./branch"
import branch(SIZE = 20) as south from "./branch"
```

```quint
module branch {
  const SIZE: int
  import account(LIMIT = SIZE) as a from "./account"
```

```text
gonnect-gen: branch.qnt:3:3: the module with this instance is itself instantiated more than once, and quint keeps only one variable branch::a::balance for all of them.
  Instantiate module account in the main module instead
```

## 10. Make every action reachable

**The traces of a run must reach every action.** Otherwise a driver method is never called, and the test fails to tell you so.

Don't:

```quint
action increment = n' = n + 1
action reset = all { n > 1000, n' = 0 }
action step = any { increment, reset }
```

```text
no trace reached these actions, so their driver methods are untested: reset
raise RunOptions.Traces or MaxSteps, or set AllowUnexercised
```

Do: choose small limits for the spec.

```quint
action reset = all { n > 10, n' = 0 }
```

If the limit has to stay, set `gonnect.RunOptions{MaxSteps: ...}`. `AllowUnexercised` turns the check off for all actions.

### Known gap: a path inside an action that no trace takes

The check counts actions, not the paths inside them. gonnect does not find such paths for you. No trace of this spec reaches the `else`, and the test passes without a message:

```quint
action increment = n' = if (n < 1000) n + 1 else 0
```

Do: declare an `observation` for the path, as in [rule 13](#13-declare-an-observation-for-each-state-that-a-run-has-to-test). Or give the path an action of its own, with a small limit. The check then covers it.

```quint
action increment = all { n < 10, n' = n + 1 }
action wrap = all { n >= 10, n' = 0 }
```

### Known gap: a rare action can be missed

Traces are random unless you set a seed. If an action is possible but rare, some runs do not reach it, and fail with the message above although nothing is wrong. This is by design. Raise `Traces` or `MaxSteps`, or make the action more likely.

You can also declare an [observation](#13-declare-an-observation-for-each-state-that-a-run-has-to-test) that only this action makes true. The check also counts the traces of observations, and quint tries far more traces for them.

```quint
action reset = all { n > 50, n' = 0, last' = "reset" }
```

```quint
observation resetDone = last == "reset"
```

## 11. Record the action yourself for `quint test`

**To replay a `run` definition, store the last action and its arguments in a sum-typed variable, and pass its name with `-action-var`.** `quint test` records state variables, but neither action names nor picks. This is `examples/counter`:

```quint
type Action = Init | Add({ by: int }) | Reset

var count: int
var lastAction: Action

action init = all { count' = 0, lastAction' = Init }
action add(by: int): bool = all { count' = count + by, lastAction' = Add({ by: by }) }
action reset = all { count' = 0, lastAction' = Reset }
```

```quint
run addThenResetTest = init.then(add(2)).then(add(3)).expect(count == 5).then(reset).expect(count == 0)
```

```go
//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec counter.qnt -action-var lastAction
```

Each variant becomes a method, and the fields of its record become the parameters:

```go
Init(ctx context.Context) error
Add(ctx context.Context, by int) error
Reset(ctx context.Context) error
```

`Run` then also uses `lastAction`. `RunTest(t, newDriver, "addThenResetTest")` replays the `run`. The variable itself is not a field of `State`.

In this mode the spec records its own actions and values, so rules 1, 2 and 4 do not apply. For example, `step` may call `add(1)`.

### Generate with `-action-var`

Without the flag, the package has no `RunTest`, and the test does not compile:

```text
counter_test.go:20:64: undefined: countermbttest.RunTest
```

The flag needs a state variable with a sum type:

```text
gonnect-gen: -action-var: "action" is not a state variable; valid names: count, lastAction
```

```text
gonnect-gen: the action variable must have a sum type, not str
```

### Set the variable in every action

Don't:

```quint
action reset = all { count' = 0, lastAction' = lastAction }
```

A step of `reset` would look like another step of the previous action, so the generator rejects it:

```text
gonnect-gen: counter.qnt:11:36: lastAction' = lastAction does not name the action of this step: gonnect-gen cannot follow the value to a variant of Action, and if it is an old one, the replay repeats an earlier action.
  Assign the variant that stands for the action, with the arguments of the action
```

Do: `lastAction' = Reset`, as above. The value may also come through a parameter, an `if`, a `match` or a `def`, as long as every path ends in a variant. The rule applies to `init`, `step` and every `run`.

### Do not call the two fields of a variant `tag` and `value`

Quint writes a variant to the trace as a record with the fields `tag` and `value`. A replay cannot tell your record from one.

Don't:

```quint
type Action = Init | Set1({ tag: str, value: int })
```

```text
gonnect-gen: tv.qnt:2:24: the fields of variant Set1 are tag and value, and traces write such a record like a variant of a sum type, so a replay could not read the arguments of the action.
  Rename one of the two fields
```

Do:

```quint
type Action = Init | Set1({ label: str, value: int })
```

### Known gap: a variant that is a pick

The generator does not look into sets. It rejects a variant that comes from a `nondet`, although that is never an old value. This is by design. Write one action for each variant.

Don't:

```quint
action change = {
  nondet a = Set(Add, Reset).oneOf()
  all { count' = if (a == Add) count + 1 else 0, lastAction' = a }
}
```

```text
gonnect-gen: counter.qnt:8:52: lastAction' = a does not name the action of this step: gonnect-gen cannot follow the value to a variant of Action, and if it is an old one, the replay repeats an earlier action.
```

Do:

```quint
action add = all { count' = count + 1, lastAction' = Add }
action reset = all { count' = 0, lastAction' = Reset }
action step = any { add, reset }
```

### Known gap: an argument that the action variable lacks

Don't:

```quint
type Action = Init | Add | Reset
```

The generator accepts this spec and prints nothing, but the method does not get the amount:

```go
Add(ctx context.Context) error
```

A check that each argument is recorded is not built yet. Do: give the variant a record with one field per argument, such as `Add({ by: int })`.

## 12. Avoid the unsupported shapes

### Known gap: specs built on Choreo

[Choreo](https://github.com/informalsystems/choreo) keeps the whole state in one record that belongs to the library:

```quint
var s: GlobalContext[p, s, m, e, ext]
```

The type of this variable is generic. This is the message for `two_phase_commit.qnt`, from the examples of Choreo:

```text
gonnect-gen: choreo.qnt:99:3: state variable two_phase_commit::choreo::s: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.
  Annotate s in module choreo with a type that lists every field
```

The annotation would have to go into the library, so the advice does not help here.

Storing the action in a field of that record does not help. `-action-var` accepts a variable, not a path into one:

```text
gonnect-gen: -action-var: "choreo::s.extensions.actionTaken" is not a state variable; valid names: two_phase_commit::choreo::s
```

Support for a path into a record is not built yet, and no option works around this. To drive an implementation, write a spec with variables of its own.

### Known gap: variables with generic types

Don't:

```quint
module mailbox {
  const CAPACITY: int
  var messages: Set[m]
```

```text
gonnect-gen: mailbox.qnt:3:3: state variable app::box::messages: BoxMessagesItem: Quint type "var" has no Go counterpart; annotate it in the spec if it is generic
```

The generator reads the declared type of the variable, also if the main module uses it with only one type. Following the type through the import is not built yet. Do: declare the type in a module that both import, and use it in the declaration.

```quint
module message {
  type Message = Ping | Pong
}
```

```quint
module mailbox {
  import message.* from "./message"
  const CAPACITY: int
  var messages: Set[Message]
```

```go
Send(ctx context.Context, m Message) error
```

### Annotate records of which quint knows only some fields

**If a parameter or a pick is a record, declare the type of the record and annotate the binding with it.** Without an annotation, quint can infer only the fields that the definition uses. That is not enough for a Go type.

Don't:

```quint
action putrec(r) = n' = r.a
```

```text
gonnect-gen: putrec.qnt:4:17: action putrec, parameter r: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.
  Annotate r with a type that lists every field; quint then also needs the types of the other parameters and of the result:
    action putrec(r: R): bool
```

Do:

```quint
type R = { a: int }
```

```quint
action putrec(r: R): bool = n' = r.a
```

A pick from a set that is a parameter has the same problem:

```quint
action from(rs) = { nondet r = rs.oneOf() n' = r.a }
```

```text
gonnect-gen: from.qnt:4:30: action go, pick r: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.
  Annotate r with a type that lists every field:
    nondet r: R = <the set>
```

Do:

```quint
action from(rs) = { nondet r: R = rs.oneOf() n' = r.a }
```

The declaration of a state variable must list every field too. Don't leave the record open with a type variable:

```quint
var n: { a: int | t }
```

```text
gonnect-gen: openvar.qnt:2:3: state variable n: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.
  Annotate n in module openvar with a type that lists every field
```

Do:

```quint
var n: { a: int }
```

### Known gap: maps with sets, lists, maps or options as keys

Go cannot compare such keys with `==` in the way that Quint does.

Don't:

```quint
var count: Set[Node] -> int
```

```text
gonnect-gen: votes.qnt:3:3: state variable count: a map key that is or contains a set has no Go counterpart
```

For the other three, the end of the message changes:

| Key | Message |
|---|---|
| `List[Node]` | `a map key that is or contains a list has no Go counterpart` |
| `Node -> int` | `a map key that is or contains a fun has no Go counterpart` |
| `Option[str]` | `a map key that is or contains a sum has no Go counterpart` |

Another Go type for such maps is not built yet. Do: use a set of records.

```quint
var count: Set[{ quorum: Set[Node], votes: int }]
action init = count' = Set()
action vote = {
  nondet quorum = Set("a", "b").powerset().oneOf()
  count' = count.filter(c => c.quorum != quorum).union(Set({ quorum: quorum, votes: 1 }))
}
```

### Known gap: integers beyond int64

Integers in Quint have no limit. In Go they become `int`. The generator cannot see the values, so `go test` reports them, before it calls the driver. Big integers are not built yet.

Don't:

```quint
action init = n' = 2^62
action double = n' = n * 2
```

```text
trace_0: step 1, action "double": spec state: n: 9223372036854775808 does not fit in a Go int
```

Do: use small numbers in the spec, and scale them in the driver. `examples/mongolock` counts time in ticks, and the driver converts a tick to a second.

### Known gap: variables that no action touches

This is a note, not an error, by design. Quint leaves a variable out of traces if neither `init` nor `step` can reach it.

```quint
var n: int
var unused: int
action init = n' = 0
action increment = n' = n + 1
```

```text
gonnect-gen: note: counter.qnt: variable unused is not in State, because no action uses it, so quint leaves it out of traces
```

Do: delete the variable, or assign it in `init` and in every action. If the actions use no variable at all, generation fails:

```text
gonnect-gen: the actions of module counter use no state variables
```

## 13. Declare an `observation` for each state that a run has to test

**An `observation` is a condition on the state. A run replays at least one trace that reaches a state where it is true, or the test fails.** Random traces alone promise nothing about a rare state. If none of them reaches it, the test passes and says nothing about it.

This counter goes back to 0 at a limit, which only the `else` does:

```quint
action increment =
  if (n < 10) all { n' = n + 1, wrapped' = false }
  else all { n' = 0, wrapped' = true }

action step = any { increment }

observation wrap = wrapped
```

After the random traces, the run asks quint for a trace that reaches `wrap`, and replays it as a subtest:

```text
--- PASS: TestSpec/observation_wrap (0.00s)
```

A difference in that trace fails the test. gonnect saves the trace like any other, as `seed_<seed>_observation_wrap.itf.json`. It never replaces a saved trace: if the file holds another trace, the new one gets the suffix `_2`, then `_3`. If a random trace fails first, the run stops there and does not look for the observations. It says so:

```text
no trace was generated for these observations, because an earlier trace failed: wrap; fix that failure first
```

You write nothing in Go. Quint evaluates the observation on the state of the spec. The replay then checks that your implementation has the same state.

Good candidates are the situations that you would write a test for by hand: a conflict, an expiry, a retry, a full queue. `mongolock.qnt` declares the case that breaks its buggy lock:

```quint
/// A process has just released a lease that it had lost, while the document of
/// the process that took the lock over is still there.
observation staleRelease = lastResult == NotFound and handles.exists(h => isStored(h))
```

### Observe the state after the step

The trace ends at the first state where the observation is true. So describe the state that the interesting step leaves behind, not the state before it. In the counter, `n == 10` would end the trace before the step to 0. The variable `wrapped` records that the step happened. The result of the last call, as in [rule 7](#the-result-of-the-last-call), often does the same.

An observation that is already true after `init` gives a trace with `init` as its only step.

### An observation that no trace reaches

With the limit 1000 instead of 10, no trace is long enough. The test fails:

```text
OBSERVATION NOT REACHED: wrap
Quint tried 10000 traces of quint's default length, and none reached it, so the implementation was not tested there.
This is a problem of the spec or of the options, not of the implementation.
seed 0x1, quint 0.35.0
raise RunOptions.ObservationSamples or MaxSteps; if the observation cannot happen, correct it or remove it from the spec
```

`gonnect.RunOptions` has two fields for observations:

- `ObservationSamples` is the number of traces that quint may try for each observation. The default is 10000.
- `NoObservations` turns the search off for a run, for all observations.

`AllowUnexercised` does not accept a missing observation. It is about actions, which the spec may contain for other reasons. An observation has no other purpose than to be reached.

`RunTest` ignores observations, because `quint test` does not look for them.

### Violated invariants during the search

Quint checks the invariants of the spec while it looks for an observation. It tries more traces than the random batch, so it can find a violation that the batch missed. The run then reports `SPEC INVARIANT VIOLATED`, as in [rule 6](#6-declare-an-invariant-if-a-run-has-to-check-it), and looks for the observation again without the invariants. The two problems have separate messages.

### Variables that no action sets

An observation can only read variables that `init` or `step` can reach. Quint cannot evaluate any other, so this is an error:

```quint
action init = n' = 0
action increment = n' = n + 1
action step = any { increment }

observation atLimit = n == limit
```

```text
gonnect-gen: counter.qnt:9:15: observation atLimit reads variable limit, which no action sets, so quint cannot evaluate it; set the variable in an action that `init` or `step` calls, or leave it out of the observation
```

### Observations of imported modules

A run looks for the same observations as plain `quint run`. These are the ones that the main module declares, and the ones that it imports under their bare name, as in `import stock.* from "./stock"`. The generator prints a note about the others:

```quint
module shop {
  import stock as s from "./stock"
```

```text
gonnect-gen: note: shop.qnt: stock.qnt:7:15: a run does not look for observation s::soldOut, because module shop does not import it under its bare name; to look for it, declare an observation in module shop that refers to it
```

Do: declare it in the main module.

```quint
observation soldOut = s::soldOut
```

A name that contains `::`, such as `observation a::b`, is an error. Rename it:

```text
gonnect-gen: counter.qnt:7:15: quint does not look for observation a::b, because its name contains `::`; rename it
```

### Known gap: an observation is tested in one trace

A run replays one trace for each observation, and only up to the first state that satisfies it. What happens after that state is left to the random traces. The same state can also be reached in other ways, with another result. If one way matters, describe it more exactly.

This is the reason for the second half of `staleRelease`. Without it, `lastResult == NotFound` is also true when nobody holds the lock any more. The buggy lock gives the right answer then, so a run could miss the bug. By design.

### Known gap: a rare observation can be missed

An observation that quint finds in only one of about 10000 traces fails some runs, although nothing is wrong. This is by design. Raise `ObservationSamples`, or choose smaller limits in the spec. Plain `quint run` tells you how often it finds each observation. This is the line for `resetDone` in [rule 10](#known-gap-a-rare-action-can-be-missed):

```text
$ quint run counter.qnt --max-samples 100000 --seed 0x1
resetDone was observed in 4 trace(s) out of 100000 explored (0.00%)
```

## 14. Assign every variable in `init` and in every action

**Give each variable a value in every step, also if the value stays the same.** Quint accepts an action that does not mention a variable, and leaves the variable out of the state after that step. The test would then have nothing to compare.

Don't:

```quint
action init = all { n' = 0, limit' = 5 }
action increment = all { n < 5, n' = n + 1 }
action step = any { increment }
```

```text
gonnect-gen: counter.qnt:6:10: step never assigns limit, so in traces the states after step have no value for limit, and the test would have nothing to compare.
  Assign limit in init and in every action, also where the value stays the same
```

Do:

```quint
action increment = all { n < 5, n' = n + 1, limit' = limit }
```

The message names `step`, because Quint requires all branches of an `any` to assign the same variables. If one action leaves a variable out, all of them do. The rule also applies to `init`, and with `-action-var` to every `run` that makes steps. It does not apply to a variable that you leave out with `-skip`.

### Known gap: a variable that only some steps assign

Quint's rule for the branches of an `any` has a hole. It overlooks an assignment that is an argument, if the called action never uses that parameter. Quint still carries the assignment out:

```quint
action finish(done: bool): bool = total' = total + 1
action add = finish(last' = Add)
action sub = total' = total - 1
action step = any { add, sub }
```

The generator accepts this spec. The run fails before it calls the driver, at the first step without the variable:

```text
trace_0: step 7, action "sub": spec state: "last" is missing from the trace, so there is nothing to compare
the spec does not assign last in this step; assign it in init and in every action, also where the value stays the same
```

This is by design, since the run reports it. Do: assign the variable in an `all`.

```quint
action add = all { finish, last' = Add }
action sub = all { total' = total - 1, last' = Sub }
```

## When the generator rejects a spec that quint accepts

The generator stops when it cannot show that every value the driver needs is in the trace. The alternative is a driver that silently gets a wrong value or none, and a test that means less than it seems to. Because the generator does not evaluate conditions, it also rejects some specs that would replay correctly. For rules 1 to 5 and 9, the cure is a rename, a singleton `nondet` or an action of its own, and none of these changes the behaviour of the spec.

What the generator still accepts without a word is in the [list of known gaps](#known-gaps).

If you cannot change the spec, for example because it is not yours, [register the actions by hand](#fallback-register-the-actions-by-hand).

## Fallback: register the actions by hand

Use the generated `Driver` when you can. When the generator rejects a spec and you cannot rewrite it, you can replay the spec without generated code. You name the actions, the picks and the state variables yourself, and gonnect reads only the traces.

[`examples/bankbyhand`](../examples/bankbyhand/bank_test.go) does this for the spec of `examples/bank`. The calls for `withdraw` and `withdrawRefused` follow the same pattern as the one for `deposit`, and are left out here:

```go
type state struct {
	Balance int   `itf:"balance"`
	Ledger  []int `itf:"ledger"`
}

type driver struct{ account bank.Account }

func (d *driver) State(context.Context) (state, error) {
	return state{Balance: d.account.Balance(), Ledger: d.account.Ledger()}, nil
}

type amount struct {
	Amount int `itf:"amount"`
}

func TestBank(t *testing.T) {
	table := replay.NewTable[*driver, state](
		replay.SpecFile("../bank/bank.qnt"),
		func(*testing.T) *driver { return &driver{} },
	)
	table.On("init", func(*driver, context.Context, struct{}) error { return nil })
	table.On("deposit", func(d *driver, _ context.Context, p amount) error {
		d.account.Deposit(p.Amount)
		return nil
	})
	table.Run(t, gonnect.RunOptions{})
}
```

What you write:

- **The spec.** `replay.SpecFile` takes the path of the spec, relative to the test file that calls it.
- **The state.** A struct with one field for each state variable. The `itf` tag is the name of the variable in the spec.
- **The driver.** Any type with a `State` method that returns that struct. It needs no other method.
- **One `On` call for each action.** The first argument is the name of the action in the spec. The last parameter of the function is a struct with one field for each `nondet` pick of the step, tagged with the name of the pick. Use `struct{}` for a step without picks.
- **The types of the fields.** Use `gonnect.Set[T]` for a set, `[]T` for a list, a Go map for a map, `*T` for an option, and a struct with tags for a record. Use a string for a sum type whose variants carry nothing.

For any other sum type, declare an interface and one type for each variant, and list them in the spec value. This is `type Shape = Dot | Circle(int) | Cloud(Set[int])`, without `Cloud`. A variant that carries a record has one field for each field of the record instead, tagged with its name:

```go
type shape interface{ isShape() }

type dot struct{}

type circle struct {
	Value int `itf:"value,payload"`
}

func (dot) isShape()    {}
func (circle) isShape() {}
```

```go
spec.Sums = []replay.Sum{
	replay.SumOf(map[string]shape{"Dot": dot{}, "Circle": circle{}, "Cloud": cloud{}}),
}
```

`Run` takes the same options as the generated `Run`, and does the same except for [observations](#observations-without-generated-code). Failing traces are saved under `testdata/<TestName>/`, beside the test file.

What you lose is the check at compile time. These mistakes show only when the test runs, and all but the last only when a trace reaches them:

| Mistake | Message of `go test` |
|---|---|
| An action without an `On` call, or with a wrong name | `step 1, action "deposit": the table has no handler for this action: gonnect-gen did not find it in the spec, or no On call names it` |
| A wrong pick name in a tag | `step 1, action "deposit": picks: "amout" is missing from the trace` |
| A state variable without a field | `spec state: "ledger" is in the trace but not in the Go type x_test.balanceOnly` |
| A field without an `itf` tag | `spec state: the field Balance of x_test.untagged has no itf tag, and the trace has no "Balance"; add the tag itf:"name", with the name that the spec uses` |
| A field that is not exported | `the field queue of x_test.state is not exported, so it cannot be filled from the trace; export it or remove it` |
| A string for a variant that carries a value | `shape: the trace holds the variant Circle with a payload, map[#bigint:5], which string would drop; use a pointer for an option, or an interface listed in Spec.Sums for another sum type` |
| A pointer for a sum type that is not an option | `shape: want None or Some for *int, got the variant Circle` |
| A `gonnect.Set` for a list | `queue: the trace holds a list, [map[#bigint:2] map[#bigint:1]], and gonnect.Set[int] would ignore its order; use []int` |
| A slice, or `type Procs gonnect.Set[int]`, for a set | `procs: the trace holds a set, and []int would compare its elements in order; use exactly gonnect.Set[int]`, or the same with `x_test.Procs would compare its elements in order; use exactly gonnect.Set[int]` |
| A map key that holds a set or a list | `sizes: map key: Go cannot compare cloud{value: Set(1)}, so it cannot be the key of a map` |
| Two `On` calls for one action | `replay: On was called twice for the action "init"` |

There is no type for a map key that Go cannot compare. Leave that variable out, or change it in the spec as in [rule 12](#known-gap-maps-with-sets-lists-maps-or-options-as-keys).

To leave a state variable out on purpose, name it in the spec value:

```go
spec := replay.SpecFile("../bank/bank.qnt")
spec.Skipped = []string{"ledger"}
```

### Observations without generated code

Nothing reads the observations out of the spec. Name each one that a run has to test:

```go
spec.Observations = []string{"jackpot"}
```

If you name none, `Run` tests none and logs this line, also if the spec declares none. You see it only with `-v` or if the test fails:

```text
if the spec declares observations, they are not checked, because the table was built with SpecFile; to check them, set their names in the Observations field of the Spec
```

### What else the fallback does not check

- Nothing checks that an invariant or an observation does not read a skipped variable. [Rule 8](#8-skip-only-what-the-implementation-cannot-observe) explains why that matters.
- A change in a file that the spec imports does not make `go test` run the test again. Use `-count=1` after such a change. A change in the spec file itself does.
- The rules of this guide are not checked. If two picks of one step have the same name, for example, quint records one value, and your function gets that value without a warning.
- If the state has a map with pointers as keys, such as `map[*int]string` for `Option[int] -> str`, two keys that point to equal values count as one. The test passes although the implementation has the key twice. Return each key once.

## Known gaps outside the spec

These gaps do not depend on how you write the spec.

### `RunTest` checks less than `Run`

`RunTest` replays one `run`. It does not report actions that the `run` never calls, it does not look for observations, it takes no options, and it does not save a failing trace.

It does not check invariants either, because `quint test` does not. This replay passes, although the second step breaks the invariant:

```quint
invariant small = count <= 5
run uncheckedTest = init.then(add(2)).then(add(9))
```

Do: add an `expect` after each step that matters. This `run` fails:

```quint
run checkedTest = init.then(add(2)).expect(small).then(add(9)).expect(small)
```

A `nondet` in the `run` gets one random value each time the test runs. The log names the seed, and `QUINT_SEED` sets it.

In this spec `Add` is never called, and its method may do anything:

```quint
run resetTest = init.then(reset)
```

Not built yet. Call `Run` in another test. It works for the same package.

### A run that ends in fail

`.fail()` says that the last action must be refused. Quint records neither that action nor a state for it, so `RunTest` has nothing to replay.

Don't:

```quint
run refusedTest = init.then(add(2)).then(add(9)).fail()
```

```text
refusedTest: the last step of this run has no state in the trace, so there is nothing to compare
RunTest does not support a run that ends in .fail(), because quint records neither the refused action nor a state for it; end the run before that step, or give the spec an action for the refusal
```

Do: give the refusal an action of its own. The driver then calls the implementation and checks that it refuses. By design.

```quint
action addRefused(by: int): bool = all { by > 5, count' = count, lastAction' = AddRefused({ by: by }) }
```

```quint
run refusedTest = init.then(add(2)).then(addRefused(9))
```

### A `State()` that leaves something out

gonnect sees the implementation only through the driver. If `State()` does not show a difference, the test passes, and gonnect cannot detect that. By design. The recommended check is mutation testing: a tool makes small changes to your implementation, and the test should fail for each one. [`examples/bank`](../examples/bank/README.md) shows the command, and a bug that goes unnoticed once `State()` no longer reports the ledger.

### A duplicate in a set

A set in Quint holds each element once. If `State()` returns an element twice in a `gonnect.Set`, the test fails, because the implementation may have done something twice. Here it queued a job again:

```text
replay.go:76: step 2, submit: states diverge
    jobs
      duplicate in impl (2 times): 1
```

By design. If the implementation may hold duplicates, remove them in `State()`, as the driver of `examples/jobqueue` does.

### A driver that calls `t.Parallel`

A run replays its traces one at a time. `newDriver` gets the `t` of one trace, and must not call `t.Parallel` on it:

```text
trace_0: t.Parallel in newDriver or in a driver method is not supported, because traces are replayed one at a time
call t.Parallel in the test itself, before the replay starts
```

By design. Call it in the test, before `Run`.

### A method without an action

If you remove an action from the spec, its method stays in the driver. Go accepts extra methods, so the driver compiles and nothing calls the method. By design. Delete the method yourself.

### A cached pass

`go test` repeats an old pass if no file that the test read has changed. Then no new traces are generated. If the generated package is in another module, an edited spec does not count as a change either. This is the output after the edit, first without and then with `-count=1`:

```text
ok  	app	(cached)
--- FAIL: TestSpec (0.01s)
```

By design of `go test`. Run `go test -count=1`, at least in CI.

### Two specs with one output

The name of the package leaves out `-`, `_`, `.` and capitals. So `job-queue.qnt` and `job_queue.qnt` in one directory both give `jobqueuembttest/jobqueue_gonnect.go`. The last one generated wins, without a message. A check is not built yet. Set `-package` for one of them.

### Stale generated code

A run reports generated code that is older than the spec or the `go:generate` line. It misses two cases, and a check for them is not built yet:

- You run the generator from a Makefile, and change its flags. Use `go generate`.
- You rename the spec, or change `-out` or `-package`. The old package stays, and a test that imports it still compiles. Delete the old directory.

### Another version of quint

gonnect relies on behaviour of quint that is not documented, such as the names and the picks in traces. It supports the versions for which this behaviour was checked: quint 0.35.0. With any other version, the generator prints a warning and goes on:

```text
gonnect-gen: warning: gonnect supports quint 0.35.0, not the installed quint 9.9.9. To check yours, run
    go run github.com/intx4/quint-gonnect/cmd/gonnect-smoke
  If every check passes, you can ignore this warning. If one fails, you can go on, but a test can be wrong without a message.
```

The command checks each assumption with a small spec of its own, in about 15 seconds. The last line is the verdict:

```text
All 29 checks passed. You can ignore the warning that gonnect does not support quint 9.9.9.
```

If a check fails, the command prints what gonnect relies on, what quint did instead, and which specs are affected. If yours is not among them, the risk is small. The command checks quint, not your spec or your driver. It does not compile generated code, and it cannot find a change in quint that nobody thought of.

A run also logs a line if quint is not supported:

```text
gonnect supports quint 0.35.0, not the installed quint 9.9.9; to check yours, run: go run github.com/intx4/quint-gonnect/cmd/gonnect-smoke
```

A quint that is too old to know `observation` or `invariant` declarations fails the test, and the message says to upgrade. If your version differs from the one that generated the code, a run logs that too. You see both lines only with `-v` or if the test fails:

```text
installed quint 9.9.9 differs from quint 0.35.0, which the Go code was generated with
```

By design. If a later quint changes a name, the replay usually fails with a missing or unknown variable or action. If it records another value for a pick, the driver gets a wrong value without a message. Use one version of quint, and run `go generate` after an update.

### A saved trace of an older spec

A saved trace records states of the spec as it was. If the spec changes its behaviour but not its types, the trace still fits the generated code. It then fails like a bug of the implementation:

```text
replay.go:76: step 1, increment: states diverge
    n
      spec: 1
      impl: 2
    after these steps:
      0. init()
      1. increment()
    replayed from specmbttest/testdata/TestSpec/seed_0x1_trace_0.itf.json
    if the behaviour of the spec changed on purpose since it was saved, delete the file
```

gonnect cannot tell the two cases apart yet. If you changed the spec on purpose, delete the file.

### A failure of the environment

If the database stops during a run, the driver returns an error, and gonnect saves the trace as if it had found a bug:

```text
replay.go:76: step 1, increment: driver method failed: dial tcp 127.0.0.1:27017: connection refused
```

```text
replay.go:38: failing trace saved to specmbttest/testdata/TestSpec/seed_0x1_trace_0.itf.json; the next runs replay it first
```

The trace passes again when the database is back. A way for a driver to mark such errors is not built yet. Do not commit the file.

### Two specs with one trace directory

By default, the saved traces of a test live beside the generated code of its spec, so two specs never share them. If you set the same `TraceDir` for two specs, each replays the traces of the other, and the run fails:

```text
replay.go:21: the saved trace traces/seed_0x1_trace_0.itf.json no longer fits the Go types: step 0, action "init": spec state: "open" is missing from the trace
    the spec changed since the trace was saved; delete the file
```

By design. Share a `TraceDir` only between runs of the same spec, as `examples/mongolock` does.

### A test binary that moved

A test finds the spec through the path of its source file. A binary of `go test -c` fails on another machine, after the source tree moved, or outside of the module if it was built with `-trimpath`. A vendored package fails too, because `go mod vendor` leaves out the spec. This is the message with `-trimpath`:

```text
run the test with `go test`, or build it without -trimpath, which can also come from GOFLAGS
```

By design, because a run needs the spec and quint anyway. Run the test with `go test`.

### A crash loses the trace

A panic in a goroutine that the driver started, `os.Exit` and the timeout of `go test` end the test binary before gonnect can save the trace. Without `-v`, the seed is lost too, because `go test` prints the log of a test only when the test ends:

```text
panic: connection pool closed
```

By design of Go. Run the test with `-v`, or set `QUINT_SEED` yourself. The seed is then known, and you can repeat the run. Recover panics in the goroutines of the driver.

### No minimisation, and one failure for each run

A run stops at the first new trace that fails, and saves that trace as it is. Some of its steps may not matter. In the [trace of `examples/mongolock`](../examples/mongolock/README.md#first-run-gonnect-finds-the-bug), the second `acquire` of `b` finds the lock busy and changes nothing. Shorter traces are not built yet. A small `MaxSteps` gives shorter ones.

### `AllowUnexercised` is all or nothing

`AllowUnexercised` accepts every action that no trace reached, not a list of them. If you set it for one rare action, a new action that never happens goes unnoticed. A list is not built yet. Change the spec so that traces reach every action, as in [rule 10](#10-make-every-action-reachable).
