# A DNS updater with a real bug

This example shows gonnect catching a missing fencing check. `dnsplan.qnt` says that the endpoint refuses a plan older than the one in use. `Endpoint.Write` in `dnsplan.go` leaves that check out, on purpose, so a slow enactor can overwrite a newer plan. You need quint and Go.

`TestDNSPlanDiverges` passes because the replay fails in the expected way. It replays the committed traces in `dnsplanmbttest/testdata/dnsplan`, so the result does not depend on random traces.

To see the failure itself:

```text
$ SHOW_DIVERGENCE=1 go test -run TestDNSPlanDiverges
--- FAIL: TestDNSPlanDiverges/saved_seed_0x3e4f6fd3_trace_5 (0.00s)
    replay.go:76: step 8, applyRejected: driver method failed: want "plan is older than the one in use", got <nil>
        after these steps:
          0. init()
          1. publish()
          2. pickUp(e: a)
          3. apply(e: a)
          4. publish()
          5. pickUp(e: b)
          6. publish()
          7. apply(e: b)
          8. applyRejected(e: a)
```

Enactor `a` picked up plan 1. Enactor `b` then wrote plan 2. At step 8, `a` writes plan 1 again. The spec refuses the write, and the code accepts it.

If you add the check to `Endpoint.Write`, the test fails and says that the bug is gone.
