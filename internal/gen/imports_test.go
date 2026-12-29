package gen

import (
	"fmt"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// writeSpec puts a main module next to a copy of testdata/imports.
func writeSpec(t *testing.T, body string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.CopyFS(dir, os.DirFS("testdata/imports")); err != nil {
		t.Fatal(err)
	}
	path := filepath.Join(dir, "top.qnt")
	if err := os.WriteFile(path, []byte("module top {\n"+body+"\n}\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

var stateField = regexp.MustCompile("(?m)^\t(\\w+) +(\\S+) +`itf:\"([^\"]+)\"`$")

// stateOf reads the fields of State from generated code, as "Go name, Go type,
// name in traces".
func stateOf(code []byte) []string {
	_, state, _ := strings.Cut(string(code), "type State struct {\n")
	state, _, _ = strings.Cut(state, "\n}")
	var fields []string
	for _, m := range stateField.FindAllStringSubmatch(state, -1) {
		fields = append(fields, strings.Join(m[1:], " "))
	}
	return fields
}

// TestImportsMatchTraces checks, for each way to import state, the generated
// names and that the variables, actions and picks are those of real traces.
func TestImportsMatchTraces(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		state      []string
		methods    []string
		files      []string
	}{
		{
			name: "everything from a module",
			body: `import plain.* from "./plain"
				var n: int
				action init = all { start, n' = 0 }
				action both = all { grow, n' = n + 1 }
				action keep = all { grow, n' = n }
				action step = any { both, keep }`,
			state:   []string{"N int n", "Total int total", "Kind Kind kind"},
			methods: []string{"Init(ctx context.Context)", "Both(ctx context.Context, by int)", "Keep(ctx context.Context, by int)"},
			files:   []string{"plain.qnt", "top.qnt"},
		},
		{
			name: "under a qualifier",
			body: `import plain as p from "./plain"
				action init = p::start
				action step = any { p::grow, { nondet z = Set(4).oneOf() p::add(z) } }`,
			state:   []string{"Total int total", "Kind Kind kind"},
			methods: []string{"Grow(ctx context.Context, by int)", "Add(ctx context.Context, by Amount)"},
		},
		{
			name: "under the module's own name",
			body: `import plain from "./plain"
				action init = plain::start
				action step = any { plain::grow }`,
			state:   []string{"Total int total", "Kind Kind kind"},
			methods: []string{"Grow(ctx context.Context, by int)"},
		},
		{
			name: "single definitions",
			body: `import plain.start from "./plain"
				import plain.grow from "./plain"
				action init = start
				action step = any { grow }`,
			state:   []string{"Total int total", "Kind Kind kind"},
			methods: []string{"Grow(ctx context.Context, by int)"},
		},
		{
			name: "an instance",
			body: `import bank(LIMIT = 5) as b from "./bank"
				action init = b::init
				action step = any { b::step, { nondet o = Set("bob").oneOf() nondet a = Set(2).oneOf() b::deposit(o, a) } }`,
			state:   []string{"BBalance int top::b::balance"},
			methods: []string{"Spend(ctx context.Context, cost int)", "Deposit(ctx context.Context, owner Owner, amount int)"},
			files:   []string{"bank.qnt", "top.qnt"},
		},
		{
			name:    "an instance without a qualifier, with its init and step",
			body:    `import bank(LIMIT = 5).* from "./bank"`,
			state:   []string{"BankBalance int top::bank::balance"},
			methods: []string{"Init(ctx context.Context)", "Spend(ctx context.Context, cost int)", "Deposit(ctx context.Context, owner Owner, amount int)"},
		},
		{
			name: "two instances of one module",
			body: `import bank(LIMIT = 5) as a from "./bank"
				import bank(LIMIT = 9) as b from "./bank"
				action init = all { a::init, b::init }
				action a_deposit(owner, amount) = all { a::deposit(owner, amount), b::balance' = b::balance }
				action bSpend = all { b::spend, a::balance' = a::balance }
				action step = any { { nondet o = Set("x").oneOf() nondet n = Set(1).oneOf() a_deposit(o, n) }, bSpend }`,
			state:   []string{"ABalance int top::a::balance", "BBalance int top::b::balance"},
			methods: []string{"ADeposit(ctx context.Context, owner Owner, amount int)", "BSpend(ctx context.Context, cost int)"},
		},
		{
			name: "an imported module that imports others",
			body: `import nested(SIZE = 4) as u from "./nested"
				import plain.* from "./plain"
				action init = all { u::begin, start }
				action round = all { u::round, total' = total + 1, kind' = kind }
				action step = any { round }`,
			state: []string{"Total int total", "Kind Kind kind", "NestedBBalance int nested::b::balance",
				"URounds int top::u::rounds", "UTotal int top::u::total", "UKind Kind top::u::kind"},
			methods: []string{"Round(ctx context.Context, picks RoundPicks)"},
			files:   []string{"bank.qnt", "nested.qnt", "plain.qnt", "top.qnt"},
		},
		{
			name: "an operator passed into an instance",
			body: `import bank(LIMIT = 5) as b from "./bank"
				var n: int
				action init = all { b::init, n' = 0 }
				action via = b::withPick(x => { nondet y = Set(x, 0).oneOf() n' = y })
				action step = any { via }`,
			state:   []string{"N int n", "BBalance int top::b::balance"},
			methods: []string{"Via(ctx context.Context, picks ViaPicks)"},
		},
		{
			name: "exported again by an instance",
			body: `import exporting(UNUSED = 0) as e from "./exporting"
				action init = e::start
				action step = any { e::grow }`,
			state:   []string{"ETotal int top::e::total", "EKind Kind top::e::kind"},
			methods: []string{"Grow(ctx context.Context, by int)"},
		},
		{
			name: "an instance of a module in the same file",
			body: `import low(K = 3) as k
				var unused: int
				action init = k::zero
				action step = any { k::up }
			}
			module low {
				const K: int
				var n: int
				action zero = n' = 0
				action up = n' = n + K`,
			state:   []string{"KN int top::k::n"},
			methods: []string{"Up(ctx context.Context)"},
			files:   []string{"top.qnt"},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := writeSpec(t, tc.body)
			code, _, err := Generate(Config{Spec: spec, Package: "top"})
			if err != nil {
				t.Fatal(err)
			}
			if got := stateOf(code); !slices.Equal(got, tc.state) {
				t.Errorf("State:\n got %q\nwant %q", got, tc.state)
			}
			for _, m := range tc.methods {
				if !strings.Contains(string(code), "\t"+m+" error\n") {
					t.Errorf("Driver lacks %s", m)
				}
			}
			for _, file := range tc.files {
				if !strings.Contains(string(code), file+`": `) {
					t.Errorf("Sources lacks %s", file)
				}
			}
			if n := strings.Count(string(code), `.qnt": `); tc.files != nil && n != len(tc.files) {
				t.Errorf("Sources has %d files, want %v", n, tc.files)
			}
			compareWithTraces(t, spec, tc.state)
		})
	}
}

// compareWithTraces checks the variables, and the pick sets of every action, in
// both directions.
func compareWithTraces(t *testing.T, spec string, state []string) {
	t.Helper()
	p, err := loadIR(spec)
	if err != nil {
		t.Fatal(err)
	}
	src, err := loadSources(spec)
	if err != nil {
		t.Fatal(err)
	}
	actions, err := inferActions(p, src, p.module("top"), "init", "step")
	if err != nil {
		t.Fatal(err)
	}
	inferred, observed := map[string]bool{}, map[string]bool{}
	for _, a := range actions {
		for _, o := range a.paths {
			var picks []string
			for _, pk := range o.picks {
				picks = append(picks, pk.name)
			}
			slices.Sort(picks)
			inferred[fmt.Sprint(a.name, picks)] = true
		}
	}
	var want []string
	for _, f := range state {
		want = append(want, f[strings.LastIndex(f, " ")+1:])
	}
	slices.Sort(want)
	for _, s := range simulate(t, spec) {
		observed[fmt.Sprint(s.action, s.picks)] = true
		if !slices.Equal(s.vars, want) {
			t.Fatalf("variables in the trace %q, want %q", s.vars, want)
		}
	}
	if !maps.Equal(inferred, observed) {
		t.Errorf("inferred %v\nobserved in traces %v", inferred, observed)
	}
}

func TestImportsRejected(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       []string
	}{
		{"one action of two instances", `import bank(LIMIT = 5) as a from "./bank"
import bank(LIMIT = 9) as b from "./bank"
action init = all { a::init, b::init }
action step = any { all { a::step, b::balance' = b::balance }, all { b::step, a::balance' = a::balance } }`,
			[]string{"top.qnt:5:27 and top.qnt:5:70: these calls of action deposit go to different instances",
				"action a_deposit(owner, amount) = a::deposit(owner, amount)", "action a_spend = a::spend"}},
		{"actions of one name in two modules", `import plain as p from "./plain"
var n: int
action grow = all { n' = n + 1, p::total' = 0, p::kind' = p::kind }
action init = all { n' = 0, p::start }
action step = any { grow, all { p::grow, n' = n } }`,
			[]string{"top.qnt:4:8 and plain.qnt:10:10: these are two different actions, but traces call both of them grow"}},
		{"an instance inside a module with two instances", `import nested(SIZE = 1) as u from "./nested"
import nested(SIZE = 2) as v from "./nested"
action init = all { u::begin, v::begin }
action step = all { u::round, v::round }`,
			[]string{"nested.qnt:6:3: the module with this instance is itself instantiated more than once", "one variable nested::b::balance"}},
		{"an exported instance", `import exporting(UNUSED = 0) as e from "./exporting"
action init = e::b::init
action step = e::b::spend`,
			[]string{"top.qnt:3:15: init reaches this module through an `export` of an instance of module bank"}},
		{"variables with one Go name", `import bank(LIMIT = 5) as b from "./bank"
var bBalance: int
action init = all { b::init, bBalance' = 0 }
action step = all { b::spend, bBalance' = 0 }`,
			[]string{"top.qnt:3:1 and bank.qnt:6:3: state variables bBalance and top::b::balance both need the State field BBalance; rename"}},
		{"a pick made by two instances", `import bank(LIMIT = 5) as a from "./bank"
import bank(LIMIT = 9) as b from "./bank"
action init = all { a::init, b::init }
action step = all { a::spend, b::spend }`,
			[]string{"bank.qnt:10:27: one step can make the nondet pick cost twice"}},
		{"no init", `import plain as p from "./plain"
action step = p::grow`,
			[]string{"module top has no action init; define it there"}},
		{"a generic variable", `import cell(ZERO = 0) as c
action init = c::clear
action step = any { c::clear }
}
module cell {
const ZERO: a
var value: { inner: a }
action clear = value' = { inner: ZERO }`,
			[]string{"top.qnt:8:1: state variable top::c::value: ", `Quint type "var" has no Go counterpart`}},
		{"a variable of an open record type", `import cell(ZERO = 0) as c
action init = c::clear
action step = any { c::clear }
}
module cell {
const ZERO: int
var value: { inner: int | t }
action clear = value' = { inner: ZERO }`,
			[]string{"top.qnt:8:1: state variable top::c::value: quint knows only some fields",
				"\n  Annotate value in module cell with a type that lists every field"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec := writeSpec(t, tc.body)
			_, _, err := Generate(Config{Spec: spec, Package: "top"})
			if err == nil {
				t.Fatal("want an error")
			}
			got := strings.NewReplacer("/private"+filepath.Dir(spec)+"/", "", filepath.Dir(spec)+"/", "").Replace(err.Error())
			for _, want := range tc.want {
				if !strings.Contains(got, want) {
					t.Errorf("want %q in\n%s", want, got)
				}
			}
		})
	}
}

// TestNamesOfImportedVariables checks the names that the flags accept, and that
// the generated code has the names of the traces.
func TestNamesOfImportedVariables(t *testing.T) {
	spec := writeSpec(t, `
		type Last = Init | Up
		import bank(LIMIT = 5) as b from "./bank"
		import recorder(START = 1) as r
		var n: int
		var unused: int
		action init = all { b::init, r::begin, n' = 0 }
		action step = all { b::spend, r::up, n' = n }
	}
	module recorder {
		type Last = Init | Up
		const START: int
		var last: Last
		action begin = last' = Init
		action up = all { START > 0, last' = Up }`)
	for _, name := range []string{"top::b::balance", "b::balance"} {
		code, notes, err := Generate(Config{Spec: spec, Package: "top", Skip: []string{name, "unused"}, ActionVar: "r::last"})
		if err != nil {
			t.Fatal(err)
		}
		for _, want := range []string{`Skipped:   []string{"top::b::balance"}`, `ActionVar: "top::r::last"`} {
			if !strings.Contains(string(code), want) {
				t.Errorf("-skip %s: generated code lacks %s\n%s", name, want, code)
			}
		}
		if got := stateOf(code); !slices.Equal(got, []string{"N int n"}) {
			t.Errorf("State: %q", got)
		}
		if len(notes) != 1 || !strings.HasPrefix(notes[0], "variable unused is not in State") {
			t.Errorf("notes: %q", notes)
		}
	}
	_, _, err := Generate(Config{Spec: spec, Package: "top", Skip: []string{"balance"}})
	if err == nil || !strings.Contains(err.Error(), "valid names: n, top::b::balance, top::r::last") {
		t.Errorf("want the valid names, got %v", err)
	}
}
