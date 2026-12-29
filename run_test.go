package gonnect_test

import (
	"crypto/sha256"
	"encoding/hex"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// expect checks the output of `go test -v` in a user's module. A want that
// starts with "!" must be absent.
func (u userModule) expect(when string, pass bool, wants ...string) string {
	u.t.Helper()
	out, err := u.run("test", "-count=1", "-v", ".")
	u.t.Logf("%s:\n%.4000s", when, out)
	if (err == nil) != pass {
		u.t.Errorf("%s: go test returned %v", when, err)
	}
	for _, want := range wants {
		text, absent := strings.CutPrefix(want, "!")
		if strings.Contains(out, text) == absent {
			u.t.Errorf("%s: want %q in the output: %v", when, text, !absent)
		}
	}
	return out
}

func (u userModule) generate() {
	u.t.Helper()
	if out, err := u.run("generate", "."); err != nil {
		u.t.Fatalf("go generate: %v\n%s", err, out)
	}
}

func sha(content []byte) string {
	sum := sha256.Sum256(content)
	return hex.EncodeToString(sum[:])
}

const (
	addsWrong   = "d.total += amount + 1"
	addsRight   = "d.total += amount"
	violation   = "SPEC INVARIANT VIOLATED: withinLimit\n"
	savedLedger = "ledgermbttest/testdata/TestLedger"
)

// TestViolatedInvariant checks that a broken spec is reported, that its traces
// are replayed anyway, and that a broken implementation is reported with it.
// A failing saved trace ends the run before quint generates anything, so the
// spec is not checked then.
func TestViolatedInvariant(t *testing.T) {
	t.Setenv("QUINT_SEED", "0x2a")
	u := newUserModule(t, "testdata/ledger", "ledger.qnt", "ledger_test.go")
	u.generate()
	u.expect("correct implementation", false,
		violation, "Fix the spec first", "seed 0x2a", "--- PASS: TestLedger/trace_99", "!states diverge")
	if saved, _ := filepath.Glob(filepath.Join(u.dir, savedLedger, "*")); len(saved) != 0 {
		t.Errorf("passing traces were saved: %v", saved)
	}
	u.edit("ledger_test.go", addsRight, addsWrong)
	u.expect("wrong implementation", false, violation, "step 1, add: states diverge", "failing trace saved to ")
	u.expect("wrong implementation, saved trace", false,
		"--- FAIL: TestLedger/saved_", "step 1, add: states diverge", "no new traces were generated", "!SPEC INVARIANT")

	u.edit("ledger_test.go", addsWrong, addsRight)
	t.Run("without --no-invariant", func(t *testing.T) {
		fakeQuint(t, `for a; do [ "$a" = --no-invariant ] && echo "Unknown argument: invariant" && exit 1; done; exec "$QUINT" "$@"`)
		userModule{t, u.dir}.expect("old quint", false, violation, "the installed quint 0.", "does not accept --no-invariant")
	})
	u.edit("ledger.qnt", "total <= 5", "total <= ")
	content, err := os.ReadFile(filepath.Join(u.dir, "ledger.qnt"))
	if err != nil {
		t.Fatal(err)
	}
	// Keep the check for a stale spec quiet, to reach the parse error.
	const generated = "ledgermbttest/ledger_gonnect.go"
	code, err := os.ReadFile(filepath.Join(u.dir, generated))
	if err != nil {
		t.Fatal(err)
	}
	u.write(generated, regexp.MustCompile(`[0-9a-f]{64}`).ReplaceAllString(string(code), sha(content)))
	u.expect("parse error", false, "QNT000", "!SPEC INVARIANT", "!--- PASS: TestLedger/trace_")
}

// TestSavedTraces follows a failing trace from its first failure to the fix.
func TestSavedTraces(t *testing.T) {
	u := newUserModule(t, "testdata/ledger", "ledger.qnt", "ledger_test.go")
	u.edit("ledger.qnt", "total <= 5", "total <= 1000")
	u.edit("ledger_test.go", addsRight, addsWrong)
	u.edit("ledger_test.go", "gonnect.RunOptions{}", `gonnect.RunOptions{Seed: "0x2a"}`)
	u.generate()
	file := savedLedger + "/seed_0x2a_trace_0.itf.json"

	u.expect("first failure", false, "QUINT_SEED=0x2a", "--- FAIL: TestLedger/trace_0", "failing trace saved to "+file, "!saved_seed")
	if _, err := os.Stat(filepath.Join(u.dir, file)); err != nil {
		t.Fatal(err)
	}
	out := u.expect("second run", false, "--- FAIL: TestLedger/saved_seed_0x2a_trace_0", "replayed from "+file, "!TestLedger/trace_0")
	if strings.Count(out, "states diverge") != 1 {
		t.Error("want exactly the saved failure")
	}
	u.edit("ledger_test.go", addsWrong, addsRight)
	u.expect("fixed", true, "--- PASS: TestLedger/saved_seed_0x2a_trace_0", "--- PASS: TestLedger/trace_99")

	t.Run("environment wins over Seed", func(t *testing.T) {
		t.Setenv("QUINT_SEED", "0x7")
		userModule{t, u.dir}.expect("QUINT_SEED", true, "QUINT_SEED=0x7", "!QUINT_SEED=0x2a")
	})

	u.edit("ledger_test.go", addsRight, addsWrong)
	u.edit("ledger_test.go", `{Seed: "0x2a"}`, `{Seed: "0x2a", NoSavedTraces: true}`)
	u.expect("turned off", false, "--- FAIL: TestLedger/trace_0", "!saved")
	u.edit("ledger_test.go", "NoSavedTraces: true", `TraceDir: "failures"`)
	u.expect("other directory", false, "failing trace saved to failures/seed_0x2a_trace_0.itf.json", "!saved_seed")

	u.edit("ledger_test.go", `, TraceDir: "failures"`, "")
	u.edit("ledger_test.go", "Total: d.total", "Sum: d.total")
	u.edit("ledger.qnt", "total", "sum")
	u.generate()
	u.expect("spec changed", false, "the saved trace "+file+" no longer fits the Go types", `"sum" is missing from the trace`, "delete the file")
}

// TestParameters checks values that reach a driver method through the parameters of
// an action, from call sites that name their picks differently.
func TestParameters(t *testing.T) {
	u := newUserModule(t, "testdata/params", "params.qnt", "params_test.go")
	u.generate()
	u.expect("as committed", true)

	u.edit("params_test.go", "d.n += amount", "d.n += amount + 1")
	u.expect("history shows parameters", false, "1. add(name: ", ", amount: ", "!delta")

	u.edit("params_test.go", "name paramsmbttest.Name, amount int", "amount int, name paramsmbttest.Name")
	u.expect("swapped parameters", false, "[build failed]", "wrong type for method Add")

	u.edit("params.qnt", "add(name, amount)", "add(name, n + 1)")
	out, err := u.run("generate", ".")
	t.Logf("state expression as argument:\n%s", out)
	for _, want := range []string{
		"params.qnt:26:17: action add, parameter amount: n + 1 is not a nondet pick",
		"nondet amount = Set(n + 1).oneOf()",
	} {
		if err == nil || !strings.Contains(out, want) {
			t.Errorf("want a generation error with %q", want)
		}
	}
}

// TestImportedState breaks the driver of examples/branches where only a variable
// of an imported module shows it, and edits the imported files.
func TestImportedState(t *testing.T) {
	const test = "branches_test.go"
	files := []string{"branches.qnt", "lib/account.qnt", "lib/journal.qnt", "lib/money.qnt"}
	u := newUserModule(t, "examples/branches", append(files, test, "branchesmbttest/branches_gonnect.go")...)
	u.expect("as committed", true, "--- PASS: TestBranches/trace_99")
	driver, err := os.ReadFile(filepath.Join(u.dir, test))
	if err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct {
		name, old, new string
		wants          []string
	}{
		{"wrong value in one instance", "b.south.balance += amount", "b.south.balance += amount + 1",
			[]string{"transfer: states diverge", "branches::south::balance\n", "!branches::north::balance\n"}},
		{"instances swapped", "d.bank.north.deposit(", "d.bank.south.deposit(",
			[]string{"north_deposit: states diverge", "branches::north::", "branches::south::"}},
		{"wrong value in a plain import", "d.bank.journal, branchesmbttest.EntryAudit)", "d.bank.journal, branchesmbttest.EntryDeposit)",
			[]string{"auditBranches: states diverge", "entries"}},
	} {
		u.write(test, strings.ReplaceAll(string(driver), "gonnect.RunOptions{}", "gonnect.RunOptions{NoSavedTraces: true}"))
		u.edit(test, tc.old, tc.new)
		u.expect(tc.name, false, tc.wants...)
	}

	u.write(test, string(driver))
	for _, file := range files {
		u.edit(file, "module ", "// edited\nmodule ")
		u.expect(file+" edited", false, file+" changed since the Go code was generated from it; run go generate", "!TestBranches/trace_")
		u.edit(file, "// edited\nmodule ", "module ")
	}
	u.expect("restored", true)
}

// TestObservations gives testdata/ledger an observation that is too rare for the
// random traces of the seed, and breaks the driver only there.
func TestObservations(t *testing.T) {
	t.Setenv("QUINT_SEED", "0x2a")
	const (
		options  = "gonnect.RunOptions{}"
		rare     = "observation jackpot = total >= 52"
		breaks   = "if d.total += amount; d.total >= 52 { d.total = 0 }"
		diverges = "add: states diverge\n"
		saved    = savedLedger + "/seed_0x2a_observation_jackpot.itf.json"
	)
	// Each case starts from a correct driver and a spec that has the rare observation.
	setup := func(t *testing.T) userModule {
		u := newUserModule(t, "testdata/ledger", "ledger.qnt", "ledger_test.go")
		u.edit("ledger.qnt", "total <= 5", "total <= 1000")
		u.edit("ledger.qnt", "invariant neverNegative = total >= 0", rare)
		return u
	}
	// runs returns the arguments of the calls of `quint run` that f makes.
	runs := func(t *testing.T, f func()) []string {
		log := filepath.Join(t.TempDir(), "log")
		t.Setenv("QUINT_LOG", log)
		f()
		content, err := os.ReadFile(log)
		if err != nil {
			t.Fatal(err)
		}
		return regexp.MustCompile(`(?m)^run .*$`).FindAllString(string(content), -1)
	}
	const logging = `echo "$@" >> "$QUINT_LOG"; exec "$QUINT" "$@"`

	t.Run("reached", func(t *testing.T) {
		u := setup(t)
		u.generate()
		fakeQuint(t, logging)
		calls := runs(t, func() {
			u.expect("correct driver", true, "--- PASS: TestLedger/trace_99", "--- PASS: TestLedger/observation_jackpot")
		})
		if len(calls) != 2 || !strings.Contains(calls[1], "--observation jackpot --max-samples 10000") {
			t.Errorf("want one call for the random traces and one for the observation, got %q", calls)
		}

		u.edit("ledger_test.go", addsRight, breaks)
		u.edit("ledger_test.go", options, "gonnect.RunOptions{NoObservations: true}")
		calls = runs(t, func() {
			u.expect("turned off", true, "--- PASS: TestLedger/trace_99", "!observation_")
		})
		if len(calls) != 1 {
			t.Errorf("turned off: want one call of quint run, got %q", calls)
		}

		u.edit("ledger_test.go", "gonnect.RunOptions{NoObservations: true}", options)
		u.expect("wrong only there", false, "--- PASS: TestLedger/trace_99", "--- FAIL: TestLedger/observation_jackpot",
			diverges, "impl: 0\n", "reproduce with QUINT_SEED=0x2a", "failing trace saved to "+saved)
		calls = runs(t, func() {
			u.expect("saved", false, "--- FAIL: TestLedger/saved_seed_0x2a_observation_jackpot", "replayed from "+saved,
				"no new traces were generated", "!TestLedger/trace_0", "!TestLedger/observation_")
		})
		if len(calls) != 0 {
			t.Errorf("a saved trace failed: want no call of quint run, got %q", calls)
		}
	})

	t.Run("not reached", func(t *testing.T) {
		u := setup(t)
		u.edit("ledger.qnt", rare, "observation never = total < 0\n  "+rare)
		u.edit("ledger_test.go", options, "gonnect.RunOptions{AllowUnexercised: true, ObservationSamples: 5000, MaxSteps: 25}")
		u.generate()
		u.expect("not reached", false,
			"OBSERVATION NOT REACHED: never\n",
			"Quint tried 5000 traces of at most 25 steps, and none reached it, so the implementation was not tested there.\n",
			"This is a problem of the spec or of the options, not of the implementation.\n",
			"seed 0x2a, quint 0.",
			"raise RunOptions.ObservationSamples or MaxSteps; if the observation cannot happen, correct it or remove it from the spec\n",
			"--- PASS: TestLedger/observation_jackpot", "!SPEC INVARIANT", "!states diverge")
		u.edit("ledger_test.go", ", ObservationSamples: 5000, MaxSteps: 25", "")
		u.expect("default budget", false, "Quint tried 10000 traces of quint's default length, and none reached it")
	})

	t.Run("earlier trace failed", func(t *testing.T) {
		u := setup(t)
		u.edit("ledger_test.go", addsRight, addsWrong)
		u.edit("ledger_test.go", options, "gonnect.RunOptions{NoSavedTraces: true}")
		u.generate()
		u.expect("random trace failed", false, "--- FAIL: TestLedger/trace_0", "!TestLedger/observation_",
			"no trace was generated for these observations, because an earlier trace failed: jackpot; fix that failure first")
	})

	// Only the trace of the observation calls the action close.
	t.Run("rare action", func(t *testing.T) {
		u := setup(t)
		u.edit("ledger.qnt", rare, "observation closed = total == -1")
		u.edit("ledger.qnt", "any { add }", "any { add, close }\n  action close = all { total >= 48, total' = -1 }")
		u.edit("ledger_test.go", "func (d *driver) State", "func (d *driver) Close(context.Context) error { d.total = -1; return nil }\n\nfunc (d *driver) State")
		u.generate()
		u.expect("exercised by the observation", true, "--- PASS: TestLedger/observation_closed")
		u.edit("ledger_test.go", options, "gonnect.RunOptions{NoObservations: true}")
		u.expect("turned off", false, "no trace reached these actions, so their driver methods are untested: close\n")
	})

	// The random traces stay below the limit, so only the hunt meets the violation.
	t.Run("violated invariant", func(t *testing.T) {
		u := setup(t)
		u.edit("ledger.qnt", rare, rare+"\n  observation never = total < 0")
		u.edit("ledger.qnt", "total <= 1000", "total <= 51")
		u.generate()
		out := u.expect("violated on the way", false, "--- PASS: TestLedger/trace_99", violation, "Fix the spec first",
			"--- PASS: TestLedger/observation_jackpot", "OBSERVATION NOT REACHED: never\n", "!NOT REACHED: jackpot")
		if n := strings.Count(out, violation); n != 1 {
			t.Errorf("want one report of the violated invariant, got %d", n)
		}
	})

	t.Run("none declared", func(t *testing.T) {
		u := setup(t)
		u.edit("ledger.qnt", rare, "")
		u.generate()
		fakeQuint(t, logging)
		if calls := runs(t, func() { u.expect("none declared", true, "!observation") }); len(calls) != 1 {
			t.Errorf("want one call of quint run, got %q", calls)
		}
		u.edit("ledger.qnt", "invariant withinLimit", rare+"\n  invariant withinLimit")
		u.expect("not regenerated", false, "ledger.qnt changed since the Go code was generated from it; run go generate", "!TestLedger/trace_")
	})

	// These are the messages of quint 0.33.1.
	t.Run("old quint", func(t *testing.T) {
		u := setup(t)
		u.generate()
		for name, tc := range map[string]struct{ unknown, script string }{
			"declaration": {"observation", `[ "$1" = run ] && echo " Error [QNT000]: extraneous input 'observation' expecting {'}', 'const', 'var'}" && exit 1; exec "$QUINT" "$@"`},
			"flag":        {"observation", `for a; do [ "$a" = --observation ] && echo "Unknown argument: observation" && exit 1; done; exec "$QUINT" "$@"`},
			// Quint reports only the first declaration that it does not know.
			"invariant first": {"invariant", `[ "$1" = run ] && echo " Error [QNT000]: extraneous input 'invariant' expecting {'}', 'const', 'var'}" && exit 1; exec "$QUINT" "$@"`},
		} {
			t.Run(name, func(t *testing.T) {
				fakeQuint(t, tc.script)
				userModule{t, u.dir}.expect("old quint", false, "the installed quint 0.",
					" does not know `"+tc.unknown+"` declarations, which the spec has; upgrade quint", "!NOT REACHED")
			})
		}
		fakeQuint(t, `[ "$1" = typecheck ] && echo " Error [QNT000]: extraneous input 'observation' expecting {'}', 'const', 'var'}" && exit 1; exec "$QUINT" "$@"`)
		if out, err := u.run("generate", "."); err == nil || !strings.Contains(out, "the installed quint is too old for it; upgrade quint") {
			t.Errorf("want a generation error with an upgrade hint, got %v\n%s", err, out)
		}
	})
}

// TestUnsupportedQuint checks that the generator only warns.
func TestUnsupportedQuint(t *testing.T) {
	const generated = "ledgermbttest/ledger_gonnect.go"
	for _, tc := range []struct{ version, warning string }{
		{"0.35.0", ""},
		{"9.9.9", ", not the installed quint 9.9.9. To check yours, run\n    go run github.com/intx4/quint-gonnect/cmd/gonnect-smoke\n"},
		{"0.35.0-rc1", ", not the installed quint 0.35.0-rc1. To check yours, run\n"},
	} {
		t.Run(tc.version, func(t *testing.T) {
			u := newUserModule(t, "testdata/ledger", "ledger.qnt", "ledger_test.go")
			fakeQuint(t, `[ "$1" = --version ] && echo `+tc.version+` && exit; exec "$QUINT" "$@"`)
			out, err := u.run("generate", ".")
			if err != nil {
				t.Fatalf("go generate: %v\n%s", err, out)
			}
			want := 1
			if tc.warning == "" {
				want = 0
			}
			if strings.Count(out, "warning:") != want || !strings.Contains(out, tc.warning) {
				t.Errorf("want %d warnings with %q, got\n%s", want, tc.warning, out)
			}
			code, err := os.ReadFile(filepath.Join(u.dir, generated))
			if err != nil || !regexp.MustCompile(`Quint: +"`+tc.version+`"`).Match(code) {
				t.Errorf("the generated code does not record quint %s: %v", tc.version, err)
			}

			// The version may be the reason why the spec cannot be read.
			u.edit("ledger.qnt", "total <= 5", "total <= ")
			out, err = u.run("generate", ".")
			if err == nil || strings.Count(out, "warning:") != want {
				t.Errorf("broken spec: want an error and %d warnings, got %v\n%s", want, err, out)
			}
		})
	}
}

// TestUnassignedVariableAtRunTime uses a spec in which only some steps assign a
// variable. Neither quint nor the generator notices.
func TestUnassignedVariableAtRunTime(t *testing.T) {
	const (
		nothing = `"last" is missing from the trace, so there is nothing to compare` + "\n"
		cure    = "the spec does not assign last in this step; assign it in init and in every action, also where the value stays the same\n"
	)
	t.Setenv("QUINT_SEED", "0x3")
	u := newUserModule(t, "testdata/partial", "partial.qnt", "partial_test.go")
	u.generate()
	u.expect("state variable", false, `trace_0: step 7, action "sub": spec state: `+nothing, cure, "!TestPartial/trace_")

	u.edit("partial_test.go", "-spec partial.qnt", "-spec partial.qnt -action-var last")
	u.generate()
	u.expect("action variable", false, "state 7: "+nothing, cure, "!TestPartial/trace_")
}

// TestSavedTraceIsKept saves two failures with one seed, which the options make
// into different traces.
func TestSavedTraceIsKept(t *testing.T) {
	const (
		first, second = savedLedger + "/seed_0x2a_trace_0.itf.json", savedLedger + "/seed_0x2a_trace_0_2.itf.json"
		short, long   = `gonnect.RunOptions{Seed: "0x2a", MaxSteps: 3}`, `gonnect.RunOptions{Seed: "0x2a", MaxSteps: 9}`
		breaksLate    = "if d.total += amount; d.total >= 9 { d.total = 0 }"
	)
	u := newUserModule(t, "testdata/ledger", "ledger.qnt", "ledger_test.go")
	u.edit("ledger.qnt", "total <= 5", "total <= 1000")
	u.edit("ledger_test.go", addsRight, addsWrong)
	u.edit("ledger_test.go", "gonnect.RunOptions{}", short)
	u.generate()
	u.expect("first failure", false, "failing trace saved to "+first+"; the next runs replay it first")
	kept, err := os.ReadFile(filepath.Join(u.dir, first))
	if err != nil {
		t.Fatal(err)
	}
	unchanged := func(when string, files int) {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(u.dir, first))
		if err != nil || string(content) != string(kept) {
			t.Errorf("%s: the first saved trace changed: %v", when, err)
		}
		if saved, _ := filepath.Glob(filepath.Join(u.dir, savedLedger, "*")); len(saved) != files {
			t.Errorf("%s: want %d saved traces, got %v", when, files, saved)
		}
	}

	out, err := u.run("test", "-count=1", "-skip=/saved_", ".")
	if err == nil || !strings.Contains(out, "failing trace saved to "+first+"; the next runs replay it first") {
		t.Errorf("same failure: %v\n%s", err, out)
	}
	unchanged("same failure", 1)

	u.edit("ledger_test.go", addsWrong, breaksLate)
	u.edit("ledger_test.go", short, long)
	u.expect("other failure", false, "--- PASS: TestLedger/saved_seed_0x2a_trace_0", "--- FAIL: TestLedger/trace_0",
		"failing trace saved to "+second+"; the next runs replay it first")
	unchanged("other failure", 2)
	u.expect("both replayed", false, "--- PASS: TestLedger/saved_seed_0x2a_trace_0 ", "--- FAIL: TestLedger/saved_seed_0x2a_trace_0_2 ")
}

// TestRunDefinitions replays `run` definitions that are not a plain list of steps.
func TestRunDefinitions(t *testing.T) {
	const test = "counter_test.go"
	u := newUserModule(t, "examples/counter", "counter.qnt", "counter.go", test)
	u.edit(test, `"github.com/intx4/quint-gonnect/examples/counter"`, `"user"`)
	u.edit(test, "func TestSimulation(t *testing.T) {\n\tcountermbttest.Run(t, newDriver, gonnect.RunOptions{Traces: 20})\n}\n", "")
	u.edit(test, "\tgonnect \"github.com/intx4/quint-gonnect\"\n", "")
	u.edit(test, `{ d.c.Add(by); return nil }`, `{ println("added", by); d.c.Add(by); return nil }`)
	u.edit("counter.qnt", "  run addThenResetTest", `  invariant small = count <= 5
  action addSmall(by: int): bool = all { by <= 5, add(by) }
  run refusedTest = init.then(addSmall(2)).then(addSmall(9)).fail()
  run overTest = init.then(add(2)).then(add(9))
  run checkedTest = init.then(add(2)).expect(small).then(add(9)).expect(small)
  run anyTest = { nondet by = 1.to(1000000).oneOf() init.then(add(by)) }
  run addThenResetTest`)
	u.generate()
	replay := func(name string, pass bool, wants ...string) string {
		t.Helper()
		content, err := os.ReadFile(filepath.Join(u.dir, test))
		if err != nil {
			t.Fatal(err)
		}
		u.write(test, regexp.MustCompile(`newDriver, "\w+"`).ReplaceAllString(string(content), `newDriver, "`+name+`"`))
		return u.expect(name, pass, wants...)
	}

	replay("refusedTest", false,
		"refusedTest: the last step of this run has no state in the trace, so there is nothing to compare\n",
		"RunTest does not support a run that ends in .fail(), because quint records neither the refused action nor a state for it; "+
			"end the run before that step, or give the spec an action for the refusal\n",
		"!does not assign")
	// Known gap: quint test checks no invariants. An expect in the run does.
	replay("overTest", true, "!INVARIANT")
	replay("checkedTest", false, "checkedTest failed after 1 test(s)")

	t.Setenv("QUINT_SEED", "0x2a")
	added := func() string {
		return regexp.MustCompile(`added \d+`).FindString(replay("anyTest", true, "QUINT_SEED=0x2a"))
	}
	if a, b := added(), added(); a == "" || a != b {
		t.Errorf("want the same pick for the same seed, got %q and %q", a, b)
	}
}

// TestFallbackObservations gives a spec with an observation to a table that is
// built by hand.
func TestFallbackObservations(t *testing.T) {
	const (
		notChecked = "if the spec declares observations, they are not checked, because the table was built with SpecFile; " +
			"to check them, set their names in the Observations field of the Spec\n"
		spec    = `replay.SpecFile("ledger.qnt")`
		options = "gonnect.RunOptions{}"
	)
	u := newUserModule(t, "testdata/ledger", "ledger.qnt")
	u.edit("ledger.qnt", "total <= 5", "total <= 1000")
	u.edit("ledger.qnt", "invariant neverNegative = total >= 0", "observation never = total < 0")
	u.write("ledger_test.go", `package ledger_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/replay"
)

type state struct {
	Total int `+"`itf:\"total\"`"+`
}

type amount struct {
	Amount int `+"`itf:\"amount\"`"+`
}

type driver struct{ total int }

func (d *driver) State(context.Context) (state, error) { return state{d.total}, nil }

func TestLedger(t *testing.T) {
	spec := replay.SpecFile("ledger.qnt")
	table := replay.NewTable[*driver, state](spec, func(*testing.T) *driver { return &driver{} })
	table.On("init", func(*driver, context.Context, struct{}) error { return nil })
	table.On("add", func(d *driver, _ context.Context, p amount) error { d.total += p.Amount; return nil })
	table.Run(t, gonnect.RunOptions{})
}
`)
	u.expect("not set", true, notChecked)
	u.edit("ledger_test.go", options, "gonnect.RunOptions{NoObservations: true}")
	u.expect("turned off", true, "!spec declares observations")
	u.edit("ledger_test.go", "gonnect.RunOptions{NoObservations: true}", options)
	u.edit("ledger_test.go", spec, spec+"\n\tspec.Observations = []string{\"never\"}")
	u.expect("set", false, "OBSERVATION NOT REACHED: never\n", "!spec declares observations")

	u.edit("ledger_test.go", "Total int `itf:\"total\"`", "Total int")
	u.expect("field without a tag", false, `trace_0: step 0, action "init": spec state: the field Total of ledger_test.state has no itf tag, `+
		`and the trace has no "Total"; add the tag itf:"name", with the name that the spec uses`, "!does not assign")
	u.edit("ledger_test.go", "Total int", "total int")
	u.edit("ledger_test.go", "state{d.total}", "state{total: d.total}")
	u.expect("field that is not exported", false, "the field total of ledger_test.state is not exported", "!does not assign")

	g := newUserModule(t, "testdata/ledger", "ledger.qnt", "ledger_test.go")
	g.edit("ledger.qnt", "total <= 5", "total <= 1000")
	g.generate()
	g.expect("generated", true, "!spec declares observations")
}
