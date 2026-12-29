# A lease lock with a real bug

This example shows how gonnect finds a bug in a lock on MongoDB, and how the trace that found it becomes a regression test. You need Docker, quint and Go. If Docker or quint is missing, the tests fail. They do not skip.

`lock.go` has one lock with two constructors:

- `NewBuggyLocker`: `Release` deletes the document of the key. It does not check who owns it.
- `NewLocker`: `Acquire` writes an owner token into the document, and `Release` deletes the document only if it still has that token. Each is one atomic MongoDB operation.

## The spec

`mongolock.qnt` says what a correct lock does. An expired document stays in the store until `acquire` takes it over. `release` leaves the store alone if another process has taken the lock over:

```quint
def isStored(h: Handle): bool = store.keys().contains(h.key) and store.get(h.key) == h.expiresAt
```

```quint
action release(h: Handle): bool = all {
  lastResult' = if (isStored(h)) Released else NotFound,
  store' = if (isStored(h)) store.mapRemove(h.key) else store,
  handles' = handles.exclude(Set(h)),
  now' = now,
}
```

The spec also declares the property that the lock is for:

```quint
/// No two processes hold an unexpired lease on the same key.
invariant mutex = KEYS.forall(k =>
  handles.filter(h => h.key == k and h.expiresAt > now).map(h => h.proc).size() <= 1
)
```

Check the spec alone first. This needs no Go code:

```text
$ quint run mongolock.qnt --invariant mutex --max-samples 200000 --max-steps 30
[ok] No violation found (3197ms at 62559 traces/second).
```

Every run of gonnect checks the invariant too, on its own traces.

Last, the spec names two states that every run has to test:

```quint
/// A process has just acquired a key while another one still has a handle from
/// an expired lease on it.
observation takeover = lastResult == Acquired and handles.exists(old =>
  old.expiresAt <= now and handles.exists(h =>
    h.key == old.key and h.proc != old.proc and isStored(h) and isLive(h.key)
  )
)

/// A process has just released a lease that it had lost, while the document of
/// the process that took the lock over is still there.
observation staleRelease = lastResult == NotFound and handles.exists(h => isStored(h))
```

The output of `quint run` above also shows how many random traces reach them:

```text
takeover was observed in 34566 trace(s) out of 200000 explored (17.28%)
staleRelease was observed in 19899 trace(s) out of 200000 explored (9.95%)
```

## First run: gonnect finds the bug

`TestBuggyLockDiverges` replays the spec on the buggy lock. The test passes if the replay fails as expected. Set `SHOW_DIVERGENCE=1` to see the failure itself. This is the output of a first run, before there was a saved trace. `QUINT_SEED` fixes the random traces. Without it, you get another seed and another failing trace:

```text
$ QUINT_SEED=0x5 SHOW_DIVERGENCE=1 go test -run TestBuggyLockDiverges .
--- FAIL: TestBuggyLockDiverges (2.17s)
    lock_test.go:68: reproduce with QUINT_SEED=0x5 go test -run '^TestBuggyLockDiverges$'
    --- FAIL: TestBuggyLockDiverges/trace_12 (0.01s)
        replay.go:76: step 8, release: states diverge
            store[k]
              spec: 6
              impl: <no such key>
            lastResult
              spec: NotFound
              impl: Released
            after these steps:
              0. init()
              1. tick()
              2. tick()
              3. acquire(p: b, k: k)
              4. tick()
              5. acquire(p: b, k: k)
              6. tick()
              7. acquire(p: a, k: k)
              8. release(h: {proc: b, key: k, expiresAt: 4})
            reproduce with QUINT_SEED=0x5 go test -run '^TestBuggyLockDiverges$'
            quint 0.35.0
        replay.go:38: failing trace saved to mongolockmbttest/testdata/mongolock/seed_0x5_trace_12.itf.json; the next runs replay it first
    lock_test.go:68: no trace was generated for these observations, because an earlier trace failed: takeover, staleRelease; fix that failure first
```

The steps tell the story. Process `b` takes the lock at time 2, and its lease ends at time 4. At time 4, process `a` takes the lock over until time 6. Then `b` releases its old lease. The spec keeps the document of `a`. The buggy lock deletes it, so another process could take the lock while `a` still holds it.

## Second run: the saved trace fails at once

gonnect saved the failing trace, and the trace is committed. The next run replays it first. It fails on the same step, so gonnect generates no new traces:

```text
$ SHOW_DIVERGENCE=1 go test -run TestBuggyLockDiverges .
--- FAIL: TestBuggyLockDiverges (2.51s)
    lock_test.go:68: reproduce with QUINT_SEED=0x9ce4aea7 go test -run '^TestBuggyLockDiverges$'
    --- FAIL: TestBuggyLockDiverges/saved_seed_0x5_trace_12 (0.02s)
        replay.go:76: step 8, release: states diverge
            store[k]
              spec: 6
              impl: <no such key>
            lastResult
              spec: NotFound
              impl: Released
```

The history of steps is the same as before. The output ends with:

```text
            replayed from mongolockmbttest/testdata/mongolock/seed_0x5_trace_12.itf.json
            if the behaviour of the spec changed on purpose since it was saved, delete the file
            quint 0.35.0
    lock_test.go:68: no new traces were generated, because a saved trace failed; fix that failure first
```

The result no longer depends on random traces. `TestBuggyLockDiverges` relies on this. It runs itself in a child process, and checks the text of the failure there.

## Without luck: the observation finds the bug

The first run needed a random trace with a stale release. About one random trace in ten has one, so 100 traces almost always contain it. The observation `staleRelease` removes the "almost". To see it alone, replace `options` in `lock_test.go` for a moment, so that the run replays no saved trace and only one random trace:

```go
var options = gonnect.RunOptions{NoSavedTraces: true, Traces: 1}
```

The random trace of this seed passes. The trace of the observation fails:

```text
$ QUINT_SEED=0x2 SHOW_DIVERGENCE=1 go test -run TestBuggyLockDiverges .
--- FAIL: TestBuggyLockDiverges (2.33s)
    lock_test.go:68: reproduce with QUINT_SEED=0x2 go test -run '^TestBuggyLockDiverges$'
    --- FAIL: TestBuggyLockDiverges/observation_staleRelease (0.02s)
        replay.go:76: step 9, release: states diverge
            store[k]
              spec: 8
              impl: <no such key>
            lastResult
              spec: NotFound
              impl: Released
            after these steps:
              0. init()
              1. acquire(p: a, k: k)
              2. tick()
              3. tick()
              4. tick()
              5. tick()
              6. tick()
              7. tick()
              8. acquire(p: b, k: k)
              9. release(h: {proc: a, key: k, expiresAt: 2})
            reproduce with QUINT_SEED=0x2 go test -run '^TestBuggyLockDiverges$'
            quint 0.35.0
```

With these options, 100 runs with 100 different seeds all failed. In 88 of them the random trace passed, and the trace of `staleRelease` found the bug. With `NoObservations: true` as well, only 12 of the 100 runs failed.

## The fixed lock

`TestFixedLockRefinesSpec` uses the same driver and the same `TraceDir`. The saved trace now passes, and gonnect goes on to 100 new traces, and then to one trace for each observation. This is a part of the output:

```text
$ go test -v -run TestFixedLockRefinesSpec .
--- PASS: TestFixedLockRefinesSpec (4.73s)
    --- PASS: TestFixedLockRefinesSpec/saved_seed_0x5_trace_12 (0.05s)
    --- PASS: TestFixedLockRefinesSpec/trace_0 (0.03s)
    --- PASS: TestFixedLockRefinesSpec/trace_1 (0.02s)
    --- PASS: TestFixedLockRefinesSpec/observation_takeover (0.03s)
    --- PASS: TestFixedLockRefinesSpec/observation_staleRelease (0.02s)
```

In your own project you have only one lock. You fix it, keep the saved trace, and need only the second test.
