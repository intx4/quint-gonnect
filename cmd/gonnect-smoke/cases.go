package main

import (
	"errors"
	"fmt"
	"os"
	"slices"
	"strings"

	"github.com/intx4/quint-gonnect/internal/gen"
	"github.com/intx4/quint-gonnect/internal/quint"
	"github.com/intx4/quint-gonnect/replay"
)

// smokeCase is one thing that gonnect relies on and that quint does not document.
type smokeCase struct {
	name    string
	relies  string
	affects string // what can go wrong for the user if a check fails
	checks  []check
}

var cases = []smokeCase{
	{
		name:    "action-name",
		relies:  "a step has the name of the first action that its branch of `any` calls",
		affects: "every spec. A test can call the wrong driver method, or fail because of an unknown action.",
		checks: []check{
			steps[abc, n](module{"actions", "first_action"}, nil,
				"init | n=0", "outer a=1 | n=1", "inner b=2 | n=2", "inner c=3 | n=3"),
			generates(module{"actions", "first_action"}, gen.Config{}, "Outer(ctx context.Context, x int) error", "Inner(ctx context.Context, x int) error"),
		},
	},
	{
		name:    "action-name-inner-any",
		relies:  "an `any` inside an action gives the step the name of the chosen inner action, and keeps the picks made before it",
		affects: "specs with an `any` inside another action or inside init.",
		checks: []check{
			steps[abc, n](module{"actions", "inner_any"}, nil, "start | n=0", "one a=7 | n=1", "two a=7 | n=2"),
			generates(module{"actions", "inner_any"}, gen.Config{}, "Start(ctx context.Context) error", "One(ctx context.Context, a int) error", "Two(ctx context.Context, a int) error"),
		},
	},
	{
		name:    "action-name-argument",
		relies:  "an action that is an argument names the step before the operator that receives it",
		affects: "specs that pass actions to other actions.",
		checks: []check{
			steps[abc, n](module{"actions", "argument_first"}, nil, "init | n=0", "one | n=1", "write | n=2", "callWith a=3 | n=3"),
		},
	},
	{
		name:    "action-name-without-any",
		relies:  "without an `any`, a step is called `step` and the first state `init`, whatever they call",
		affects: "specs whose step or init has no `any`.",
		checks: []check{
			steps[abc, n](module{"actions", "step_block"}, nil, "init | n=0", "step a=4 | n=4"),
			steps[abc, n](module{"actions", "step_call"}, nil, "init | n=0", "step | n=1"),
			generates(module{"actions", "step_block"}, gen.Config{}, "Init(ctx context.Context) error", "Step(ctx context.Context, a int) error"),
		},
	},
	{
		name:    "picks-of-taken-branch",
		relies:  "a step records the picks of the branch that it took, and none of a branch that failed or of an earlier step",
		affects: "specs with guards. A driver method can get a value that the step did not use.",
		checks: []check{
			steps[abc, n](module{"picks", "only_taken"}, nil, "init | n=0", "write b=2 | n=2", "clear | n=0"),
		},
	},
	{
		name:    "picks-on-some-paths",
		relies:  "a pick inside `if` or `match` is recorded only if the step makes it",
		affects: "specs with a nondet inside `if` or `match`. A driver method can get a value instead of nil.",
		checks: []check{
			steps[abc, n](module{"picks", "some_paths"}, nil, "init | n=0", "flip a=1 b=2 | n=3", "flip a=1 | n=0"),
			generates(module{"picks", "some_paths"}, gen.Config{}, "Flip(ctx context.Context, x int, b *int) error"),
			stepsWith[abc, struct {
				N   int `itf:"n"`
				Msg msg `itf:"msg"`
			}]([]replay.Sum{msgs}, module{"picks", "by_variant"}, nil, "init | n=0 msg=Nil", "react b=2 | n=2 msg=Num", "react a=1 | n=1 msg=Nil"),
			generates(module{"picks", "by_variant"}, gen.Config{}, "A *int `itf:\"a,optional\"` B *int `itf:\"b,optional\"`"),
		},
	},
	{
		name:    "picks-from-state",
		relies:  "a pick from a set that depends on the state has its value at that step",
		affects: "specs that pass a computed value, such as `nondet a = Set(n + 1).oneOf()`.",
		checks: []check{
			steps[abc, n](module{"picks", "computed"}, []string{"--max-steps", "2"}, "init | n=0", "write a=1 | n=1", "write a=2 | n=2"),
		},
	},
	{
		name:    "picks-of-one-name",
		relies:  "of two picks with one name, quint records the outer one if they are nested, and otherwise the last",
		affects: "tables written by hand, for specs that use a nondet name twice in one step. gonnect-gen rejects such specs.",
		checks: []check{
			steps[abc, struct {
				N int `itf:"n"`
				M int `itf:"m"`
			}](module{"picks", "same_name"}, nil, "init | n=0 m=0", "nested a=1 | n=2 m=0", "beside a=4 | n=3 m=4", "twice a=6 | n=5 m=6"),
		},
	},
	{
		name:    "call-arguments",
		relies:  "the picks of a step tell which call of an action it made, and the types of quint tell their names and aliases",
		affects: "specs that pass picks to actions with parameters. A driver method can get the wrong arguments.",
		checks: []check{
			steps[abc, n](module{"picks", "calls"}, nil, "init | n=0", "add a=1 b=2 | n=3", "add c=3 | n=6"),
			generates(module{"picks", "calls"}, gen.Config{},
				"// Adds two numbers. Add(ctx context.Context, low Low, high High) error",
				`Picks: []string{"a", "b"}, Args: map[string]string{"high": "b", "low": "a"}`,
				`Picks: []string{"c"}, Args: map[string]string{"high": "c", "low": "c"}`),
		},
	},
	{
		name:    "names-of-imports",
		relies:  "variables and actions of a module imported without constants keep their bare names",
		affects: "specs that import state from other modules. A test fails because of a missing or unknown variable.",
		checks: []check{
			steps[abc, n](module{"names", "import_all"}, nil, "init | n=0", "grow a=1 | n=1"),
			steps[abc, n](module{"names", "import_as"}, nil, "init | n=0", "grow a=1 | n=1"),
			steps[abc, n](module{"names", "import_single"}, nil, "init | n=0", "grow a=1 | n=1"),
			generates(module{"names", "import_as"}, gen.Config{}, "Grow(ctx context.Context, a int) error", "type State struct { N int `itf:\"n\"` }"),
		},
	},
	{
		name:    "names-of-instances",
		relies:  "a variable of an instance has the prefix `main::name::`, its actions have none, and --init and --step find them",
		affects: "specs that import a module with constants. A test fails because of a missing or unknown variable.",
		checks: []check{
			steps[abc, struct {
				N int `itf:"instance_as::b::n"`
			}](module{"names", "instance_as"}, []string{"--init", "b::init", "--step", "b::step"},
				"init | instance_as::b::n=0", "fill a=5 | instance_as::b::n=5"),
			steps[abc, struct {
				N int `itf:"instance_all::limited::n"`
			}](module{"names", "instance_all"}, nil,
				"init | instance_all::limited::n=0", "fill a=5 | instance_all::limited::n=5"),
			steps[abc, struct {
				A int `itf:"two_instances::a::n"`
				B int `itf:"two_instances::b::n"`
			}](module{"names", "two_instances"}, nil,
				"init | two_instances::a::n=0 two_instances::b::n=0",
				"a_fill a=5 | two_instances::a::n=5 two_instances::b::n=0",
				"b_fill a=6 | two_instances::a::n=0 two_instances::b::n=6"),
			generates(module{"names", "instance_as"}, gen.Config{Init: "b::init", Step: "b::step"},
				"Fill(ctx context.Context, a int) error", "type State struct { BN int `itf:\"instance_as::b::n\"` }"),
			generates(module{"names", "instance_all"}, gen.Config{}, "type State struct { LimitedN int `itf:\"instance_all::limited::n\"` }"),
			generates(module{"names", "two_instances"}, gen.Config{},
				"type State struct { AN int `itf:\"two_instances::a::n\"` BN int `itf:\"two_instances::b::n\"` }"),
		},
	},
	{
		name:    "names-of-nested-instances",
		relies:  "a variable of an instance inside another module has the name of that module as its prefix",
		affects: "specs that import a module which itself imports one with constants. A test fails because of a missing or unknown variable.",
		checks: []check{
			steps[abc, struct {
				M int `itf:"m"`
				N int `itf:"middle::x::n"`
			}](module{"names", "inside_import"}, nil, "init | m=0 middle::x::n=0", "both a=3 | m=1 middle::x::n=3"),
			steps[abc, struct {
				M int `itf:"inside_instance::o::m"`
				N int `itf:"sized::x::n"`
			}](module{"names", "inside_instance"}, nil,
				"init | inside_instance::o::m=0 sized::x::n=0", "both a=3 | inside_instance::o::m=1 sized::x::n=3"),
			generates(module{"names", "inside_import"}, gen.Config{}, "type State struct { M int `itf:\"m\"` MiddleXN int `itf:\"middle::x::n\"` }"),
			generates(module{"names", "inside_instance"}, gen.Config{}, "type State struct { OM int `itf:\"inside_instance::o::m\"` SizedXN int `itf:\"sized::x::n\"` }"),
		},
	},
	{
		name:    "one-variable-for-nested-instances",
		relies:  "two instances of a module share the variables of an instance inside it",
		affects: "only specs that gonnect-gen rejects for this reason. It may now reject them without need.",
		checks: []check{
			steps[abc, struct {
				U int `itf:"two_holders::u::m"`
				V int `itf:"two_holders::v::m"`
				N int `itf:"holder::x::n"`
			}](module{"rejected", "two_holders"}, nil,
				"init | two_holders::u::m=0 two_holders::v::m=0 holder::x::n=0",
				"step | two_holders::u::m=1 two_holders::v::m=2 holder::x::n=2"),
			refuses(module{"rejected", "two_holders"}, "quint keeps only one variable holder::x::n for all of them"),
		},
	},
	{
		name:    "untouched-variables",
		relies:  "a variable that no action uses is missing from traces",
		affects: "specs that declare a variable and never use it. A test fails because of an unknown variable.",
		checks: []check{
			steps[abc, n](module{"steps", "untouched"}, nil, "init | n=0", "grow | n=1"),
		},
	},
	{
		name:    "unassigned-variables",
		relies:  "a variable that a step does not assign is missing from the state after that step",
		affects: "specs with a step that leaves out a variable. A test can compare an old value without a message.",
		checks: []check{
			steps[abc, struct {
				N int  `itf:"n"`
				M *int `itf:"m,optional"`
			}](module{"steps", "unassigned"}, []string{"--max-steps", "2"}, "init | n=0 m=0", "mark | n=1 m=1", "skip | n=2"),
		},
	},
	{
		name:    "values",
		relies:  "gonnect can decode every Quint type that it supports, and derive its Go type",
		affects: "specs that use the type named above. A test fails, or gets a wrong value.",
		checks: []check{
			decodesValues,
			generates(module{"values", "values"}, gen.Config{}, valuesState,
				"Shape interface{ isShape() }", "ShapeBox struct { W int `itf:\"w\"` H int `itf:\"h\"` }", "ShapeTagged struct { Value Job `itf:\"value,payload\"` }"),
		},
	},
	{
		name:    "big-integers",
		relies:  "an integer beyond 64 bits is in the trace with all its digits, so that a test can refuse it",
		affects: "specs with very large integers. A driver can get a rounded value.",
		checks:  []check{refusesBigInteger},
	},
	{
		name:    "inferred-types",
		relies:  "quint infers the types of picks and parameters without annotation, and keeps the aliases of annotated ones",
		affects: "every spec. The parameters of a driver method can lose their alias types or have wrong types.",
		checks: []check{
			generates(module{"values", "inferred"}, gen.Config{},
				"Choose(ctx context.Context, q Proc, task Job, ok bool) error",
				"Take(ctx context.Context, p Proc) error",
				"Submit(ctx context.Context, count int, job Job) error",
				"type Proc string"),
		},
	},
	{
		name:    "trace-files",
		relies:  "--n-traces, --max-steps and --out-itf give numbered files that start with init, have no absolute path, and end where no step is possible",
		affects: "every spec. A test can replay fewer traces than you asked for, and saved traces can depend on the machine.",
		checks:  []check{writesTraceFiles},
	},
	{
		name:    "seed",
		relies:  "one --seed gives the same traces again, and another seed gives others",
		affects: "every spec. You cannot repeat a failure with its seed, only with the saved trace.",
		checks:  []check{repeatsSeed},
	},
	{
		name:    "violated-invariant",
		relies:  "a violated invariant makes `quint run` fail with the verdict `violation` and its name, and --no-invariant turns the check off",
		affects: "specs with an `invariant`. A test can miss a violation, or stop at one without replaying a trace.",
		checks:  []check{violates(module{"declarations", "broken"})},
	},
	{
		name:    "runtime-error",
		relies:  "a runtime error of the spec has another verdict than a violated invariant",
		affects: "specs with runtime errors. A test can report the wrong reason.",
		checks: []check{func(l *lab) error {
			return l.fails(module{"declarations", "crashing"}, nil, "error")
		}},
	},
	{
		name:    "observation",
		relies:  "--observation gives one trace that ends at the first state where the observation holds, and otherwise the verdict `not observed`",
		affects: "specs with an `observation`. A test can pass without reaching it.",
		checks: []check{
			reaches(module{"declarations", "counting"}, []string{"--observation", "three"}, "init | n=0", "grow | n=1", "grow | n=2", "grow | n=3"),
			reaches(module{"declarations", "broken"}, []string{"--observation", "six", "--no-invariant"},
				"init | n=0", "grow | n=1", "grow | n=2", "grow | n=3", "grow | n=4", "grow | n=5", "grow | n=6"),
			func(l *lab) error {
				return l.fails(module{"declarations", "counting"}, nil, quint.NotObserved, "--observation", "never")
			},
		},
	},
	{
		name:    "observation-seed",
		relies:  "one seed gives the same trace of an observation for any number of threads",
		affects: "specs with an `observation`. You cannot repeat a failure with its seed on another machine.",
		checks:  []check{ignoresThreads},
	},
	{
		name:    "declarations-found",
		relies:  "a run checks the invariants, and knows the observations, that the main module imports under their bare name",
		affects: "specs that import an `invariant` or an `observation`. A test can leave them out without a message.",
		checks: []check{
			declares[n]("by_import"), declares[n]("by_single_import"), declares[n]("by_export"),
			declares[struct {
				N int `itf:"by_instance::checked_instance::n"`
			}]("by_instance"),
		},
	},
	{
		name:    "declarations-ignored",
		relies:  "a run ignores invariants under a qualifier, such as p::low, and those with `::` in their name",
		affects: "specs with such invariants. A test can fail on them, or accept a -skip of a variable that they read.",
		checks: []check{
			ignoresInvariants(module{"declarations", "qualified"}),
			ignoresInvariants(module{"declarations", "colons"}),
		},
	},
	{
		name:    "quint-test",
		relies:  "`quint test --match` writes one trace of the named run, with a state for each step and the variable that records the action",
		affects: "specs generated with -action-var. RunTest can replay the wrong steps.",
		checks: []check{
			replaysRun,
			generates(module{"recorded", "recorded"}, gen.Config{ActionVar: "last"},
				"Add(ctx context.Context, by int) error", "Name(ctx context.Context, value string) error", "Reset(ctx context.Context) error",
				"type State struct { N int `itf:\"n\"` }"),
		},
	},
	{
		name:    "source-positions",
		relies:  "`quint parse` gives the position of the expressions of `quint typecheck`, and lists every file that it read",
		affects: "every spec. Messages can name a wrong line, and an edit of an imported file can go unnoticed.",
		checks: []check{
			refuses(module{"rejected", "bad_argument"}, "rejected.qnt:6:27: action add, parameter by: n + 1 is not a nondet pick"),
			generates(module{"names", "import_all"}, gen.Config{}, `lib.qnt": "`, `names.qnt": "`),
		},
	},
	{
		name:    "rejected-by-quint",
		relies:  "quint rejects a step that assigns a variable only in some branches, or assigns two variables with one name in traces, and says why",
		affects: "specs with such a mistake. gonnect-gen does not look for it.",
		checks: []check{
			refuses(module{"uneven", "uneven"}, "Expected [n] and [n,m] to be the same"),
			refuses(module{"clash", "clash"}, "Multiple updates of variable n"),
		},
	},
}

// first returns the steps of the first trace file.
func first[S any](files []string) ([]string, error) { return read[abc, S](files[0], "") }

// reaches checks the one trace that quint writes for args.
func reaches(m module, args []string, want ...string) check {
	return func(l *lab) error {
		files, printed, err := l.traces(m, "run", append([]string{"--mbt", "--max-samples", "100"}, args...)...)
		if err != nil {
			return fmt.Errorf("%w\n%s", err, printed)
		}
		got, err := first[n](files)
		if err != nil {
			return err
		}
		return compare("trace of "+m.name, got, want)
	}
}

// declares checks that a run finds the invariant low and the observation high of
// another module, and that the generator knows it. S has the variables of the
// module.
func declares[S any](name string) check {
	m := module{"declarations", name}
	return func(l *lab) error {
		if err := violates(m)(l); err != nil {
			return err
		}
		files, err := l.simulate(m, "--no-invariant", "--observation", "high")
		if err != nil {
			return err
		}
		trace, err := first[S](files)
		if err != nil {
			return err
		}
		if len(trace) != 4 { // init, and three steps to n > 2
			return fmt.Errorf("the trace that reaches observation high of %s has %d states, want 4", name, len(trace))
		}
		return generates(m, gen.Config{}, `Observations: []string{"high"}`)(l)
	}
}

func ignoresInvariants(m module) check {
	return func(l *lab) error {
		_, err := l.simulate(m)
		return err
	}
}

func refusesBigInteger(l *lab) error {
	files, err := l.simulate(module{"values", "big"})
	if err != nil {
		return err
	}
	_, err = first[n](files)
	const want = "1180591620717411303424 does not fit in a Go int"
	if err == nil || !strings.Contains(err.Error(), want) {
		return fmt.Errorf("2^70 in a trace gives the error %v, want: %s", err, want)
	}
	return nil
}

func writesTraceFiles(l *lab) error {
	for name, want := range map[string][]string{
		"endless": {"init | n=0", "grow | n=1", "grow | n=2", "grow | n=3"},
		"blocked": {"init | n=0", "grow | n=1", "grow | n=2"},
	} {
		files, err := l.simulate(module{"steps", name}, "--max-steps", "3")
		if err != nil {
			return err
		}
		if len(files) != 20 {
			return fmt.Errorf("writes %d trace files for --n-traces 20", len(files))
		}
		for _, file := range files {
			got, err := first[n]([]string{file})
			if err == nil {
				err = compare("trace of "+name, got, want)
			}
			if err != nil {
				return err
			}
			content, err := os.ReadFile(file)
			if err != nil {
				return err
			}
			if strings.Contains(string(content), l.specs) {
				return errors.New("writes the absolute path of the spec into the trace")
			}
		}
	}
	return nil
}

func repeatsSeed(l *lab) error {
	run := func(seed string) ([]string, error) {
		dir, err := os.MkdirTemp(l.out, "")
		if err != nil {
			return nil, err
		}
		files, printed, err := l.spec(module{"picks", "random"}, seed).Traces(l.ctx, dir, "run", "--mbt", "--n-traces", "5", "--max-samples", "5")
		if err != nil {
			return nil, fmt.Errorf("%w\n%s", err, printed)
		}
		var all []string
		for _, file := range files {
			trace, err := first[n]([]string{file})
			if err != nil {
				return nil, err
			}
			all = append(all, trace...)
		}
		return all, nil
	}
	one, err1 := run("0x2a")
	again, err2 := run("0x2a")
	other, err3 := run("0x2b")
	if err := errors.Join(err1, err2, err3); err != nil {
		return err
	}
	if !slices.Equal(one, again) {
		return errors.New("gives different traces for one seed")
	}
	if slices.Equal(one, other) {
		return errors.New("gives the same traces for two seeds")
	}
	return nil
}

func ignoresThreads(l *lab) error {
	var traces [][]string
	for _, threads := range []string{"1", "2", "7"} {
		files, printed, err := l.traces(module{"declarations", "rare"}, "run",
			"--mbt", "--observation", "large", "--max-samples", "10000", "--n-threads", threads)
		if err != nil {
			return fmt.Errorf("%w\n%s", err, printed)
		}
		trace, err := first[n](files)
		if err != nil {
			return err
		}
		traces = append(traces, trace)
	}
	for _, trace := range traces[1:] {
		if err := compare("trace with more threads", trace, traces[0]); err != nil {
			return err
		}
	}
	return nil
}

func replaysRun(l *lab) error {
	files, printed, err := l.traces(module{"recorded", "recorded"}, "test", "--match", "^sumTest$", "--max-samples", "1")
	if err != nil {
		return fmt.Errorf("%w\n%s", err, printed)
	}
	if len(files) != 1 {
		return fmt.Errorf("writes %d traces for one run", len(files))
	}
	got, err := read[struct {
		By    *int    `itf:"by,optional"`
		Value *string `itf:"value,optional"`
	}, n](files[0], "last")
	if err != nil {
		return err
	}
	return compare("trace of sumTest", got,
		[]string{"Init | n=0", "Add by=2 | n=2", "Add by=3 | n=5", "Add by=3 | n=8", "Name value=x | n=8", "Reset | n=0"})
}

func decodesValues(l *lab) error {
	files, err := l.simulate(module{"values", "values"})
	if err != nil {
		return err
	}
	trace, err := replay.ReadTrace[struct{}, values](files[0], "", shapes)
	if err != nil {
		return fmt.Errorf("gonnect cannot read the trace: %w", err)
	}
	return compareValues(trace[0].State, wantValues)
}
