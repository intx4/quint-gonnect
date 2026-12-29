package gonnect_test

import (
	"context"
	"errors"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/replay"
	"github.com/intx4/quint-gonnect/testdata/accountmbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec testdata/account.qnt -out testdata/accountmbttest/account_gonnect.go

type accountDriver struct {
	balance   int
	outcome   accountmbttest.Outcome
	overdraws bool // deliberate bug
}

func (d *accountDriver) Init(context.Context) error {
	d.outcome = accountmbttest.OutcomeOpened{}
	return nil
}

func (d *accountDriver) Deposit(_ context.Context, amount int) error {
	d.balance += amount
	d.outcome = accountmbttest.OutcomeAccepted{}
	return nil
}

func (d *accountDriver) Withdraw(_ context.Context, amount int) error {
	if missing := amount - d.balance; missing > 0 && !d.overdraws {
		d.outcome = accountmbttest.OutcomeRejected{Missing: missing}
		return nil
	}
	d.balance -= amount
	d.outcome = accountmbttest.OutcomeAccepted{}
	return nil
}

func (d *accountDriver) State(context.Context) (accountmbttest.State, error) {
	return accountmbttest.State{Balance: d.balance, Outcome: d.outcome}, nil
}

func newAccount(*testing.T) accountmbttest.Driver { return &accountDriver{} }

func newOverdrawing(*testing.T) accountmbttest.Driver { return &accountDriver{overdraws: true} }

func TestAccount(t *testing.T) {
	accountmbttest.Run(t, newAccount, failing)
}

// depositWith replaces the Deposit method of a correct driver.
type depositWith struct {
	accountDriver
	deposit func() error
}

func (d *depositWith) Deposit(context.Context, int) error { return d.deposit() }

type panickingState struct{ accountDriver }

func (*panickingState) State(context.Context) (accountmbttest.State, error) { panic("no state") }

// One step after init can only be a deposit.
func TestAllowUnexercised(t *testing.T) {
	accountmbttest.Run(t, newAccount, gonnect.RunOptions{MaxSteps: 1, AllowUnexercised: true})
}

// failures are tests that must fail. TestFailures runs each in a child process
// and checks what a user would see.
var failures = map[string]struct {
	run    func(*testing.T)
	args   []string // for the test binary
	want   []string
	reject string
}{
	"diverging state": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, newOverdrawing, failing)
		},
		want: []string{
			"reproduce with QUINT_SEED=0x2a go test -run '^TestFailures$'",
			", withdraw: states diverge\n",
			"balance\n",
			"  impl: -",
			"  spec: OutcomeRejected{missing: ",
			"after these steps:\n",
			"0. init()\n",
			"1. deposit(amount: ",
		},
		reject: "no trace reached",
	},
	"method error": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, func(*testing.T) accountmbttest.Driver {
				return &depositWith{deposit: func() error { return errors.New("disk on fire") }}
			}, failing)
		},
		want: []string{"step 1, deposit: driver method failed: disk on fire", "1. deposit(amount: "},
	},
	"panicking method": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, func(*testing.T) accountmbttest.Driver {
				return &depositWith{deposit: func() error { panic("boom") }}
			}, failing)
		},
		want: []string{
			"--- FAIL: TestFailures/trace_0",
			"step 1, deposit: driver method panicked: boom\n",
			"0. init()\n", "1. deposit(amount: ",
			"        reproduce with QUINT_SEED=0x2a", // indented, so part of the failure
			"gonnect_test.go:", "goroutine ",
			"failing trace saved to traces/seed_0x2a_trace_0.itf.json",
		},
		reject: "[recovered",
	},
	"panicking State": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, func(*testing.T) accountmbttest.Driver { return &panickingState{} }, failing)
		},
		want: []string{"step 0, init: State panicked: no state\n", "0. init()\n", "goroutine "},
	},
	"driver skips the test": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, func(t *testing.T) accountmbttest.Driver { t.Skip("no database"); return nil }, failing)
		},
		want: []string{"--- FAIL: TestFailures/trace_0", "no database", "newDriver ended the test before any step was replayed"},
	},
	"method skips the test": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, func(t *testing.T) accountmbttest.Driver {
				return &depositWith{deposit: func() error { t.SkipNow(); return nil }}
			}, failing)
		},
		want: []string{"--- FAIL: TestFailures/trace_0", "step 1, deposit: the driver ended the test", "1. deposit(amount: "},
	},
	"parallel newDriver": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, func(t *testing.T) accountmbttest.Driver { t.Parallel(); return &accountDriver{} }, failing)
		},
		want: []string{
			"--- FAIL: TestFailures (",
			"trace_0: t.Parallel in newDriver or in a driver method is not supported, because traces are replayed one at a time\n" +
				"        call t.Parallel in the test itself, before the replay starts\n",
		},
		reject: "no step was replayed",
	},
	"parallel method": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, func(t *testing.T) accountmbttest.Driver {
				return &depositWith{deposit: func() error { t.Parallel(); return nil }}
			}, failing)
		},
		want:   []string{"trace_0: t.Parallel in newDriver or in a driver method is not supported"},
		reject: "states diverge",
	},
	"action registered twice": {
		run: func(*testing.T) {
			table := replay.NewTable[*accountDriver, accountmbttest.State](
				replay.SpecFile("testdata/account.qnt"),
				func(*testing.T) *accountDriver { return &accountDriver{} },
			)
			for range 2 {
				table.On("init", func(d *accountDriver, ctx context.Context, _ struct{}) error { return d.Init(ctx) })
			}
		},
		want: []string{`panic: replay: On was called twice for the action "init"`},
	},
	"every trace filtered out": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, newAccount, failing)
		},
		args: []string{"-test.skip=TestFailures/trace_"},
		want: []string{"no step was replayed"},
	},
	"missing quint": {
		run: func(t *testing.T) {
			dir := t.TempDir()
			tool, err := exec.LookPath("go")
			if err == nil {
				err = os.Symlink(tool, filepath.Join(dir, "go")) // needed with -trimpath
			}
			if err != nil {
				t.Fatal(err)
			}
			t.Setenv("PATH", dir)
			accountmbttest.Run(t, newAccount, failing)
		},
		want: []string{"quint is not installed or not on the PATH, so nothing can be replayed"},
	},
	"no traces": {
		run: func(t *testing.T) {
			fakeQuint(t, `[ "$1" = --version ] && echo 0.35.0; exit 0`)
			accountmbttest.Run(t, newAccount, failing)
		},
		want: []string{"produced no trace, so nothing can be replayed"},
	},
	"other quint version": {
		run: func(t *testing.T) {
			fakeQuint(t, `[ "$1" = --version ] && echo 9.9.9 && exit; exec "$QUINT" "$@"`)
			accountmbttest.Run(t, newOverdrawing, failing)
		},
		want: []string{
			"installed quint 9.9.9 differs from quint 0.",
			"-run '^TestFailures$'\n            installed quint 9.9.9 differs",
			", not the installed quint 9.9.9; to check yours, run: go run github.com/intx4/quint-gonnect/cmd/gonnect-smoke\n",
			"withdraw: states diverge",
		},
	},
	"supported quint version": {
		run: func(t *testing.T) {
			fakeQuint(t, `[ "$1" = --version ] && echo 0.35.0 && exit; exec "$QUINT" "$@"`)
			accountmbttest.Run(t, newOverdrawing, failing)
		},
		want:   []string{"withdraw: states diverge"},
		reject: "installed quint",
	},
	"unexercised action": {
		run: func(t *testing.T) {
			accountmbttest.Run(t, newAccount, gonnect.RunOptions{MaxSteps: 1, TraceDir: failing.TraceDir})
		},
		want: []string{"no trace reached these actions, so their driver methods are untested: withdraw\n"},
	},
}

// fakeQuint puts a shell script before quint on the PATH. The script finds the
// real one in $QUINT.
func fakeQuint(t *testing.T, script string) {
	t.Helper()
	quint, err := exec.LookPath("quint")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "quint"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("QUINT", quint)
	t.Setenv("PATH", dir+string(filepath.ListSeparator)+os.Getenv("PATH"))
}

// failing keeps the traces of the cases below out of the repository: each case
// runs in a temporary directory, and the default is beside the generated code.
var failing = gonnect.RunOptions{TraceDir: "traces"}

func TestFailures(t *testing.T) {
	const env = "GONNECT_FAILURE"
	if name := os.Getenv(env); name != "" {
		failures[name].run(t)
		return
	}
	for name, tc := range failures {
		t.Run(name, func(t *testing.T) {
			exe, err := os.Executable()
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), exe, append(tc.args, "-test.run=^TestFailures$")...)
			cmd.Dir = newUserModule(t, ".").dir
			cmd.Env = append(os.Environ(), env+"="+name, "QUINT_SEED=0x2a")
			out, err := cmd.CombinedOutput()
			if _, ok := errors.AsType[*exec.ExitError](err); !ok {
				t.Fatalf("want a failing test, got %v\n%s", err, out)
			}
			for _, want := range tc.want {
				if !strings.Contains(string(out), want) {
					t.Errorf("output lacks %q", want)
				}
			}
			if tc.reject != "" && strings.Contains(string(out), tc.reject) {
				t.Errorf("output must not contain %q", tc.reject)
			}
			t.Logf("output:\n%.3000s", out)
		})
	}
}

// TestSpecChangeBreaksTheBuild copies this test into a user's module, edits the
// spec there and reruns the generator.
func TestSpecChangeBreaksTheBuild(t *testing.T) {
	for name, tc := range map[string]struct{ old, new, want string }{
		"unchanged": {},
		"new pick": {
			old:  "    nondet amount = 1.to(10).oneOf()\n    all {",
			new:  "    nondet amount = 1.to(10).oneOf()\n    nondet memo = Set(\"rent\", \"food\").oneOf()\n    all { memo != \"\",",
			want: "wrong type for method Deposit",
		},
		"changed pick type": {
			old:  "nondet amount = 1.to(10).oneOf()\n    all { balance' = balance + amount,",
			new:  "nondet amount = Set(\"1\", \"2\").oneOf()\n    all { amount != \"\", balance' = balance + 1,",
			want: "wrong type for method Deposit",
		},
		"new action": {
			old:  "  action step = any {",
			new:  "  action close = all { balance' = 0, outcome' = outcome }\n  action step = any {\n    close,",
			want: "missing method Close",
		},
		"renamed action": {
			old:  "withdraw",
			new:  "payOut",
			want: "missing method PayOut",
		},
	} {
		t.Run(name, func(t *testing.T) {
			u := newUserModule(t, ".", "gonnect_test.go", "testdata/account.qnt", "testdata/money.qnt")
			if tc.old != "" {
				u.edit("testdata/account.qnt", tc.old, tc.new)
			}
			if out, err := u.run("generate", "."); err != nil {
				t.Fatalf("go generate: %v\n%s", err, out)
			}
			out, err := u.run("test", "-run", "^TestAccount$", ".")
			t.Logf("go test:\n%s", out)
			if tc.want == "" {
				if err != nil {
					t.Error("the unchanged spec must pass")
				}
				return
			}
			if !strings.Contains(out, "[build failed]") || !strings.Contains(out, tc.want) {
				t.Errorf("want a compile error at %s", tc.want)
			}
		})
	}
}

// TestPicksOfOneType edits the order and the names of two picks that share a
// type. The driver must stay right or stop compiling.
func TestPicksOfOneType(t *testing.T) {
	const payer, payee = "nondet payer = PEOPLE.oneOf()", "nondet payee = PEOPLE.oneOf()"
	for name, tc := range map[string]struct {
		file, old, new string
		want           []string // empty if the test must pass
	}{
		"unchanged": {},
		"reordered in the spec": {
			file: "transfer.qnt",
			old:  payer + "\n    " + payee,
			new:  payee + "\n    " + payer,
		},
		"renamed in the spec": {
			file: "transfer.qnt", old: "payee", new: "recipient",
			want: []string{"[build failed]", "picks.Payee undefined"},
		},
		"positional method": {
			file: "transfer_test.go",
			old:  "picks transfermbttest.SendPicks) error {",
			new:  "payee, payer string) error {\n\tpicks := transfermbttest.SendPicks{payer, payee}",
			want: []string{"[build failed]", "wrong type for method Send"},
		},
		"confused in the method body": {
			file: "transfer_test.go",
			old:  "send(picks.Payer, picks.Payee)",
			new:  "send(picks.Payee, picks.Payer)",
			want: []string{"send: states diverge"},
		},
	} {
		t.Run(name, func(t *testing.T) {
			u := newUserModule(t, "testdata/transfer", "transfer.qnt", "transfer_test.go")
			if tc.file != "" {
				u.edit(tc.file, tc.old, tc.new)
			}
			if out, err := u.run("generate", "."); err != nil {
				t.Fatalf("go generate: %v\n%s", err, out)
			}
			out, err := u.run("test", ".")
			t.Logf("go test:\n%s", out)
			if (err == nil) != (len(tc.want) == 0) {
				t.Errorf("go test returned %v", err)
			}
			for _, want := range tc.want {
				if !strings.Contains(out, want) {
					t.Errorf("output lacks %q", want)
				}
			}
		})
	}
}

// TestSkip removes the -skip flag of examples/turnstile, whose driver does not
// track the skipped variable.
func TestSkip(t *testing.T) {
	const test, generated = "turnstile_test.go", "turnstilembttest/turnstile_gonnect.go"
	u := newUserModule(t, "examples/turnstile", test, "turnstile.qnt", generated)
	expect := func(when string, wants ...string) {
		t.Helper()
		out, err := u.run("test", ".")
		t.Logf("%s:\n%s", when, out)
		if (err == nil) != (len(wants) == 0) {
			t.Errorf("%s: go test returned %v", when, err)
		}
		for _, want := range wants {
			if !strings.Contains(out, want) {
				t.Errorf("%s: output lacks %q", when, want)
			}
		}
	}
	expect("as committed")
	u.edit(generated, `[]string{"inside"}`, "nil")
	expect("variable neither in State nor declared as skipped", `"inside" is in the trace but not in the Go type turnstilembttest.State`)
	u.edit(generated, "nil,", `[]string{"inside"},`)
	u.edit(test, " -skip inside", "")
	expect("flag removed, not regenerated", "the go:generate line in "+test+" changed", "run go generate")
	if out, err := u.run("generate", "."); err != nil {
		t.Fatalf("go generate: %v\n%s", err, out)
	}
	expect("flag removed, regenerated", "enter: states diverge", "inside\n", "only in spec: {name: ")
	u.edit(test, "-spec turnstile.qnt", "-spec turnstile.qnt -skip insde")
	out, err := u.run("generate", ".")
	t.Logf("misspelled flag:\n%s", out)
	if err == nil || !strings.Contains(out, `"insde" is not a state variable that can be skipped; valid names: locked, inside`) {
		t.Error("want an error that lists the valid names")
	}
}

// userModule is a temporary module, called user, that depends on this one.
type userModule struct {
	t   *testing.T
	dir string
}

func newUserModule(t *testing.T, from string, files ...string) userModule {
	t.Helper()
	root, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	u := userModule{t, t.TempDir()}
	u.write("go.mod", "module user\n\ngo 1.27\n\nrequire github.com/intx4/quint-gonnect v0.0.0\n\n"+
		"replace github.com/intx4/quint-gonnect => "+root+"\n")
	for _, file := range files {
		content, err := os.ReadFile(filepath.Join(from, file))
		if err != nil {
			t.Fatal(err)
		}
		// The copied test must import the code generated in its own module.
		u.write(file, generatedImport(from).ReplaceAllString(string(content), `"user/$1"`))
	}
	return u
}

func generatedImport(from string) *regexp.Regexp {
	return regexp.MustCompile(`"` + path.Join("github.com/intx4/quint-gonnect", from) + `/([a-z/]*mbttest)"`)
}

func (u userModule) write(file, content string) {
	u.t.Helper()
	target := filepath.Join(u.dir, file)
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		u.t.Fatal(err)
	}
	if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
		u.t.Fatal(err)
	}
}

func (u userModule) edit(file, old, new string) {
	u.t.Helper()
	content, err := os.ReadFile(filepath.Join(u.dir, file))
	if err != nil {
		u.t.Fatal(err)
	}
	if !strings.Contains(string(content), old) {
		u.t.Fatalf("%s lacks %q", file, old)
	}
	u.write(file, strings.ReplaceAll(string(content), old, new))
}

func (u userModule) run(args ...string) (string, error) {
	cmd := exec.CommandContext(u.t.Context(), "go", args...)
	cmd.Dir = u.dir
	out, err := cmd.CombinedOutput()
	return string(out), err
}
