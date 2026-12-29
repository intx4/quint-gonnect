package gen

import (
	"encoding/json"
	"errors"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"maps"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// TestInferenceMatchesTraces checks the static inference against what quint
// really reports, in both directions: nothing in the traces is missing from the
// inferred signatures, and nothing inferred is absent from the traces.
func TestInferenceMatchesTraces(t *testing.T) {
	const spec = "testdata/tricky.qnt"
	p, err := loadIR(spec)
	if err != nil {
		t.Fatal(err)
	}
	src, err := loadSources(spec)
	if err != nil {
		t.Fatal(err)
	}
	actions, err := inferActions(p, src, &p.Modules[len(p.Modules)-1], "init", "step")
	if err != nil {
		t.Fatal(err)
	}
	inferred := map[string]map[string]bool{} // action -> pick -> optional
	for _, a := range actions {
		inferred[a.name] = map[string]bool{}
		picks, err := mergePicks(p, a.paths)
		if err != nil {
			t.Fatal(err)
		}
		for _, pk := range picks {
			inferred[a.name][pk.name] = pk.optional
		}
	}

	steps := map[string]int{}
	made := map[string]map[string]int{}
	for _, s := range simulate(t, spec) {
		steps[s.action]++
		if made[s.action] == nil {
			made[s.action] = map[string]int{}
		}
		for _, name := range s.picks {
			made[s.action][name]++
		}
	}

	observed := map[string]map[string]bool{}
	for action, picks := range made {
		observed[action] = map[string]bool{}
		for name, n := range picks {
			observed[action][name] = n < steps[action]
		}
	}
	got, _ := json.MarshalIndent(inferred, "", " ")
	want, _ := json.MarshalIndent(observed, "", " ")
	if string(got) != string(want) {
		t.Errorf("inferred (pick: optional)\n%s\nobserved in traces\n%s", got, want)
	}
}

type traceStep struct {
	action string
	picks  []string // sorted
	vars   []string // sorted
}

func simulate(t *testing.T, spec string) []traceStep {
	t.Helper()
	dir := t.TempDir()
	out, err := exec.Command("quint", "run", spec, "--mbt", "--seed", "1", "--n-traces", "50", "--max-samples", "50",
		"--verbosity", "0", "--out-itf", filepath.Join(dir, "{seq}.itf.json")).CombinedOutput()
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	files, _ := filepath.Glob(filepath.Join(dir, "*.itf.json"))
	var steps []traceStep
	for _, file := range files {
		content, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		var trace struct {
			States []struct {
				Action string                          `json:"mbt::actionTaken"`
				Picks  map[string]struct{ Tag string } `json:"mbt::nondetPicks"`
			}
		}
		var raw struct{ States []map[string]any }
		if err := errors.Join(json.Unmarshal(content, &trace), json.Unmarshal(content, &raw)); err != nil {
			t.Fatal(err)
		}
		for i, s := range trace.States {
			step := traceStep{action: s.Action}
			for name := range raw.States[i] {
				if name != "#meta" && !strings.HasPrefix(name, "mbt::") {
					step.vars = append(step.vars, name)
				}
			}
			slices.Sort(step.vars)
			for name, pick := range s.Picks {
				if pick.Tag == "Some" {
					step.picks = append(step.picks, name)
				}
			}
			slices.Sort(step.picks)
			steps = append(steps, step)
		}
	}
	return steps
}

// TestCallSitesMatchTraces checks that the pick sets by which a replay tells
// calls apart are exactly the ones that quint records.
func TestCallSitesMatchTraces(t *testing.T) {
	const spec = "testdata/calls.qnt"
	p, err := loadIR(spec)
	if err != nil {
		t.Fatal(err)
	}
	src, err := loadSources(spec)
	if err != nil {
		t.Fatal(err)
	}
	actions, err := inferActions(p, src, &p.Modules[0], "init", "step")
	if err != nil {
		t.Fatal(err)
	}
	sigs, err := signatures(p, src, actions)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	inferred := map[string]bool{}
	for _, s := range sigs {
		for _, site := range s.sites {
			call := fmt.Sprint(s.name, site.Picks)
			inferred[call] = true
			got[call] = fmt.Sprint(site.Args)
		}
	}
	want := map[string]string{
		"add[a b c]": "map[unused:b x:a]",
		"add[a]":     "map[unused:a x:a]",
		"outer[o]":   "map[z:o]",
		"opt[d r]":   "map[r:r x:d]",
		"opt[d]":     "map[x:d]",
		"sub[e]":     "map[y:e]",
		"sub[m y]":   "map[y:y]",
	}
	if !maps.Equal(got, want) {
		t.Errorf("call sites:\n got %v\nwant %v", got, want)
	}
	observed := map[string]bool{}
	for _, s := range simulate(t, spec) {
		if s.action != "init" {
			observed[fmt.Sprint(s.action, s.picks)] = true
		}
	}
	if !maps.Equal(inferred, observed) {
		t.Errorf("inferred %v\nobserved in traces %v", inferred, observed)
	}
}

// TestGeneratedCodeCompiles covers names that clash with the generated code.
func TestGeneratedCodeCompiles(t *testing.T) {
	root, err := filepath.Abs("../..")
	if err != nil {
		t.Fatal(err)
	}
	t.Chdir(t.TempDir())
	write := func(name, content string) {
		if err := os.WriteFile(name, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write("go.mod", "module names\n\ngo 1.27\n\nrequire github.com/intx4/quint-gonnect v0.0.0\n\n"+
		"replace github.com/intx4/quint-gonnect => "+root+"\n")
	write("names.qnt", `module names {
		type Driver = { d: int }
		type Run = On | Off
		type WalkPicks = { steps: int }
		var state: Driver
		var model: Run
		var walked: WalkPicks
		action init = all { state' = { d: 0 }, model' = Off, walked' = { steps: 0 } }
		action jump_ = {
			nondet d = Set({ d: 1 }).oneOf()
			nondet ctx = Set(On, Off).oneOf()
			nondet h = Set(1).oneOf()
			nondet p = Set(["p"]).oneOf()
			nondet func = Set(true).oneOf()
			nondet string = Set("s").oneOf()
			all { h > 0, p != [string], func, state' = d, model' = ctx, walked' = walked }
		}
		action walk = {
			nondet d = Set(1, 2).oneOf()
			nondet ctx = Set(1, 2).oneOf()
			all { walked' = { steps: d + ctx }, state' = state, model' = model }
		}
		action step = any { jump_, walk }
	}`)
	code, _, err := Generate(Config{Spec: "names.qnt", Package: "names"})
	if err != nil {
		t.Fatal(err)
	}
	write("names_gonnect.go", string(code))
	if out, err := exec.Command("go", "vet", ".").CombinedOutput(); err != nil {
		t.Errorf("%v\n%s\n%s", err, out, code)
	}
}

// TestDeclaredNamesAreUnique gives the generator names that clash in Go. Go
// refuses a second declaration, but the generator itself does not notice one.
func TestDeclaredNamesAreUnique(t *testing.T) {
	for _, tc := range []struct {
		name, body string
		want       []string // types and constants, sorted
		problem    string
	}{
		{"two types and an action with one pick", `
			type DepositPicks = int
			type Deposit_Picks = str
			var x: DepositPicks
			action init = x' = 0
			action deposit = { nondet n = Set(1).oneOf() x' = n }
			action other = { nondet s: Deposit_Picks = Set("a").oneOf() all { s == "a", x' = x } }
			action step = any { deposit, other }`,
			[]string{"DepositPicks", "Driver", "SpecDepositPicks", "State"}, ""},
		{"a type and an action with parameters", `
			type AddPicks = int
			type Add_Picks = str
			var x: AddPicks
			action init = x' = 0
			action add(a: int, b: int): bool = x' = a + b
			action other = { nondet s: Add_Picks = Set("a").oneOf() all { s == "a", x' = x } }
			action step = any { { nondet a = Set(1).oneOf() nondet b = Set(1).oneOf() add(a, b) }, other }`,
			[]string{"AddPicks", "Driver", "SpecAddPicks", "State"}, ""},
		{"a type and a struct of picks", `
			type DepositPicks = int
			var x: DepositPicks
			action init = x' = 0
			action deposit = { nondet n = Set(1).oneOf() nondet m = Set(1).oneOf() x' = n + m }
			action step = any { deposit }`,
			[]string{"DepositPicks", "Driver", "SpecDepositPicks", "State"}, ""},
		{"an action with the name of a type that ends in Picks", `
			type DepositPicks = int
			var x: DepositPicks
			action init = x' = 0
			action deposit = { nondet n = Set(1).oneOf() x' = n }
			action depositPicks = x' = x
			action step = any { deposit, depositPicks }`,
			nil, "action depositPicks needs the Driver method DepositPicks, but the generated file already declares DepositPicks"},
		{"types with the names of the generator", `
			type Driver = int
			type Run = str
			type State = { a: int }
			var c: Driver
			var d: Run
			var e: State
			action init = all { c' = 1, d' = "", e' = { a: 1 } }
			action step = all { c' = c, d' = d, e' = e }`,
			[]string{"Driver", "SpecDriver", "SpecRun", "SpecState", "State"}, ""},
		{"a variant and a type", `
			type Color = Red | Blue
			type ColorRed = int
			var c: Color
			var d: ColorRed
			action init = all { c' = Red, d' = 0 }
			action step = all { c' = Blue, d' = d }`,
			[]string{"Color", "ColorBlue", "ColorRed", "Driver", "SpecColorRed", "State"}, ""},
		{"two variants", `
			type Color = A_b | AB(int)
			var c: Color
			action init = c' = A_b
			action step = c' = AB(1)`,
			[]string{"Color", "ColorAB", "Driver", "SpecColorAB", "State"}, ""},
		{"three types", `
			type Foo_Bar = int
			type FooBar = str
			type Foo_bar = bool
			var a: Foo_Bar
			var b: FooBar
			var c: Foo_bar
			action init = all { a' = 0, b' = "", c' = true }
			action step = all { a' = a, b' = b, c' = c }`,
			nil, "two spec names map to the Go name SpecFooBar; rename one of them"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "unique.qnt")
			if err := os.WriteFile(path, []byte("module unique {"+tc.body+"\n}"), 0o644); err != nil {
				t.Fatal(err)
			}
			code, _, err := Generate(Config{Spec: path, Package: "unique"})
			if tc.problem != "" {
				if err == nil || !strings.Contains(err.Error(), tc.problem) {
					t.Errorf("want an error containing %q, got %v", tc.problem, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			file, err := parser.ParseFile(token.NewFileSet(), "", code, 0)
			if err != nil {
				t.Fatal(err)
			}
			var got []string
			for _, d := range file.Decls {
				general, ok := d.(*ast.GenDecl)
				if !ok {
					continue
				}
				for _, s := range general.Specs {
					switch s := s.(type) {
					case *ast.TypeSpec:
						got = append(got, s.Name.Name)
					case *ast.ValueSpec:
						if general.Tok == token.CONST {
							got = append(got, s.Names[0].Name)
						}
					}
				}
			}
			slices.Sort(got)
			if !slices.Equal(got, tc.want) {
				t.Errorf("declared %q, want %q", got, tc.want)
			}
		})
	}
}

// TestMethodSignatures checks when picks are positional and when a struct names
// them.
func TestMethodSignatures(t *testing.T) {
	path := filepath.Join(t.TempDir(), "shapes.qnt")
	if err := os.WriteFile(path, []byte(`module shapes {
		var n: int
		action init = n' = 0
		action none = n' = n
		action _money::pay_out2 = n' = n
		action distinct = {
			nondet by = Set(1).oneOf()
			nondet up = Set(true).oneOf()
			n' = if (up) n + by else n
		}
		action shared = {
			nondet low = Set(1).oneOf()
			nondet up = Set(true).oneOf()
			nondet high = Set(2).oneOf()
			n' = if (up) high else low
		}
		action sharedOptional = {
			nondet up = Set(true, false).oneOf()
			if (up) {
				nondet a = Set(1).oneOf()
				nondet b = Set(2).oneOf()
				n' = a + b
			} else n' = n
		}
		type Low = int
		type High = int
		action aliased = {
			nondet low: Low = Set(1).oneOf()
			nondet high: High = Set(2).oneOf()
			n' = low + high
		}
		action typed(low: Low, high: High): bool = n' = low + high
		action untyped(low: int, up: bool, high: int): bool = n' = if (up) high else low
		action step = any {
			none, _money::pay_out2, distinct, shared, sharedOptional, aliased,
			{ nondet a = Set(1).oneOf() nondet b = Set(2).oneOf() typed(a, b) },
			{ nondet a = Set(1).oneOf() nondet b = Set(true).oneOf() untyped(a, b, a) },
		}
	}`), 0o644); err != nil {
		t.Fatal(err)
	}
	code, notes, err := Generate(Config{Spec: path, Package: "shapes"})
	if err != nil {
		t.Fatal(err)
	}
	wantNotes := []string{
		"action shared: low and high are both int; the driver gets them as fields of SharedPicks",
		"action sharedOptional: a and b are both *int; the driver gets them as fields of SharedOptionalPicks",
		"action untyped: low and high are both int, so a driver that swaps them compiles; if they are int, str or bool, give each a type alias",
	}
	if !slices.Equal(notes, wantNotes) {
		t.Errorf("notes:\n%s", strings.Join(notes, "\n"))
	}
	for _, want := range []string{
		"\tNone(ctx context.Context) error\n",
		"\tMoneyPayOut2(ctx context.Context) error\n",
		"m.On(\"_money::pay_out2\", ",
		"\tDistinct(ctx context.Context, by int, up bool) error\n",
		"\tShared(ctx context.Context, picks SharedPicks) error\n",
		"type SharedPicks struct {\n\tLow  int  `itf:\"low\"`\n\tUp   bool `itf:\"up\"`\n\tHigh int  `itf:\"high\"`\n}",
		"\tSharedOptional(ctx context.Context, picks SharedOptionalPicks) error\n",
		"picks.A is nil",
		"\tAliased(ctx context.Context, low Low, high High) error\n",
		"\tTyped(ctx context.Context, low Low, high High) error\n",
		"\tUntyped(ctx context.Context, low int, up bool, high int) error\n",
		"type Low int\n",
	} {
		if !strings.Contains(string(code), want) {
			t.Errorf("generated code lacks %q", want)
		}
	}
	if strings.Contains(string(code), "DistinctPicks") {
		t.Error("picks of different types need no struct")
	}
	if t.Failed() {
		t.Logf("%s", code)
	}
}

// TestRecordedActionNames checks name clashes when the variants of a sum type
// name the actions.
func TestRecordedActionNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "recorded.qnt")
	if err := os.WriteFile(path, []byte(`module recorded {
	type Action = Init | RunTest
	var n: int
	var last: Action
	action init = all { n' = 0, last' = Init }
	action step = all { n' = n, last' = RunTest }
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	_, _, err := Generate(Config{Spec: path, Package: "recorded", ActionVar: "last"})
	const want = "recorded.qnt:2:23: action RunTest needs the Driver method RunTest, but the generated file already declares RunTest"
	if err == nil || !strings.Contains(err.Error(), want) {
		t.Errorf("want an error containing %q, got %v", want, err)
	}
}

// TestRepeatedPickNames checks that a name may be reused where no step makes both
// picks, and where the spec records its own values.
func TestRepeatedPickNames(t *testing.T) {
	path := filepath.Join(t.TempDir(), "reuse.qnt")
	if err := os.WriteFile(path, []byte(`module reuse {
	type Action = Init | Add({ k: int })
	var n: int
	var last: Action
	action init = all { n' = 0, last' = Init }
	action add = { nondet k = Set(1).oneOf() all { n' = k, last' = Add({ k: k }) } }
	action sub = { nondet k = Set(2).oneOf() all { n' = k, last' = Add({ k: k }) } }
	action hidden = { nondet k = Set(3).oneOf() all { k > 0, add } }
	action step = any { add, sub }
	action recorded = any { hidden }
}`), 0o644); err != nil {
		t.Fatal(err)
	}
	for _, cfg := range []Config{{}, {Step: "recorded", ActionVar: "last"}} {
		cfg.Spec, cfg.Package = path, "reuse"
		if _, _, err := Generate(cfg); err != nil {
			t.Error(err)
		}
	}
}

// TestAttributedSteps checks shapes that lose nothing: the recorded action makes
// all changes of the step, whatever stands beside it.
func TestAttributedSteps(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"guards beside the action", `
			action step = any { all { n < 5, { nondet by = Set(1).oneOf() add(by) } } }`,
			"Add(ctx context.Context, by int)"},
		{"a pick that only a guard uses", `
			action step = any { { nondet by = Set(1).oneOf() nondet coin = Set(1, 2).oneOf() all { coin > 1, add(by) } } }`,
			"Add(ctx context.Context, by int)"},
		{"a checking action after the action", `
			action ok = n < 9
			action step = any { { nondet by = Set(1).oneOf() all { add(by), ok } } }`,
			"Add(ctx context.Context, by int)"},
		{"actions chosen by a condition", `
			action reset = n' = 0
			action step = any { { nondet by = Set(1).oneOf() if (n > 3) reset else add(by) } }`,
			"Add(ctx context.Context, by int)"},
		{"a step that is one block", `
			action step = { nondet by = Set(1).oneOf() all { n < 5, n' = n + by } }`,
			"Step(ctx context.Context, by int)"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "good.qnt")
			body := "module good {\nvar n: int\naction init = n' = 0\naction add(by: int): bool = n' = n + by\n" + tc.body + "\n}"
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			code, _, err := Generate(Config{Spec: path, Package: "good"})
			if err != nil {
				t.Fatal(err)
			}
			if !strings.Contains(string(code), "\t"+tc.want+" error\n") {
				t.Errorf("Driver lacks %s", tc.want)
			}
		})
	}
}

// TestRecordedSteps checks that every step names its action in the action
// variable.
func TestRecordedSteps(t *testing.T) {
	for _, tc := range []struct{ name, body, want string }{
		{"variants, directly and through definitions", `
			pure def pick(k: int): Action = if (k > 2) Reset else Add({ by: k })
			action note(a: Action): bool = last' = a
			action add = { nondet k = Set(1, 5).oneOf() all { n' = n + k, note(pick(k)) } }
			action step = any { add }
			run twice = init.then(2.reps(_ => add)).then(all { n' = 0, note(Reset) })`, ""},
		{"several steps in a branch", `
			action add = all { n' = n + 1, last' = Add({ by: 1 }) }
			action step = any { add.then(add) }`, ""},
		{"the previous value", `
			action reset = all { n' = 0, last' = last }
			action step = any { reset }`,
			"rec.qnt:7:33: last' = last does not name the action of this step"},
		{"the previous value, through a definition", `
			action note(a: Action): bool = last' = a
			action reset = all { n' = 0, note(last) }
			action step = any { reset }`,
			"rec.qnt:7:35: last' = a does not name the action of this step"},
		{"the previous value on one path", `
			action reset = all { n' = 0, last' = if (n > 0) Reset else last }
			action step = any { reset }`,
			"does not name the action of this step"},
		{"the previous value in a run", `
			action step = all { n' = 0, last' = Reset }
			run stale = init.then(all { n' = 5, last' = last })`,
			"rec.qnt:8:40: last' = last does not name"},
		{"a variant that is a pick", `
			action any1 = { nondet a = Set(Reset, Init).oneOf() all { n' = 0, last' = a } }
			action step = any { any1 }`,
			"last' = a does not name the action of this step"},
		{"the previous value in a second call through a wrapper", `
			action assignLast(v: Action): bool = last' = v
			action record(v: Action): bool = assignLast(if (n > 0) v else v)
			action reset = all { n' = 0, record(Reset) }
			action stale = all { n' = n, record(last) }
			action step = any { reset, stale }`,
			"rec.qnt:7:41: last' = v does not name the action of this step"},
		{"the previous value in a second call through two wrappers", `
			action assignLast(v: Action): bool = last' = v
			action inner(v: Action): bool = assignLast(if (n > 0) v else v)
			action record(v: Action): bool = inner(if (n > 1) v else v)
			action reset = all { n' = 0, record(Reset) }
			action stale = all { n' = n, record(last) }
			action step = any { reset, stale }`,
			"rec.qnt:7:41: last' = v does not name the action of this step"},
		{"the previous value in a lambda of a second call", `
			action call(f: int => bool): bool = f(1)
			action record(v: Action): bool = call(_ => last' = v)
			action reset = all { n' = 0, record(Reset) }
			action stale = all { n' = n, record(last) }
			action step = any { reset, stale }`,
			"rec.qnt:8:47: last' = v does not name the action of this step"},
		{"the previous value in a local definition of a second call", `
			action record(v: Action): bool = { action assignLast = last' = v assignLast }
			action reset = all { n' = 0, record(Reset) }
			action stale = all { n' = n, record(last) }
			action step = any { reset, stale }`,
			"rec.qnt:7:59: last' = v does not name the action of this step"},
		{"new variants through one wrapper", `
			action assignLast(v: Action): bool = last' = v
			action call(f: Action => bool, v: Action): bool = f(if (n > 0) v else v)
			action record(v: Action): bool = call(w => assignLast(w), if (n > 0) v else v)
			action reset = all { n' = 0, record(Reset) }
			action again = all { n' = 0, record(Reset) }
			action add = { nondet k = Set(1).oneOf() all { n' = n + k, record(Add({ by: k })) } }
			action step = any { reset, again, add }`, ""},
		{"no assignment", `
			action reset = n' = 0
			action step = any { reset }`,
			"rec.qnt:8:11: step never assigns last"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "rec.qnt")
			body := "module rec {\ntype Action = Init | Add({ by: int }) | Reset\nvar n: int\nvar last: Action\naction init = all { n' = 0, last' = Init }\n" + tc.body + "\n}"
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			_, _, err := Generate(Config{Spec: path, Package: "rec", ActionVar: "last"})
			if tc.want == "" {
				if err != nil {
					t.Error(err)
				}
			} else if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error containing %q, got %v", tc.want, err)
			}
		})
	}
}

// TestRecordedPayloads checks which payloads of the action variable a replay can
// read. It reads them before it knows their type, and a trace writes the variant
// X(1) as { tag: "X", value: 1 }.
func TestRecordedPayloads(t *testing.T) {
	const refused = "pay.qnt:4:22: the fields of variant Go are tag and value, and traces write such a record like a variant of a sum type, " +
		"so a replay could not read the arguments of the action.\n  Rename one of the two fields"
	for _, tc := range []struct{ name, payload, value, want string }{
		{"both fields", "{ tag: str, value: int }", `{ tag: "a", value: 1 }`, refused},
		{"both fields, in the other order and of other types", "{ value: str, tag: int }", `{ tag: 1, value: "a" }`, refused},
		{"both fields, through an alias", "Tagged", `{ tag: "a", value: 1 }`, refused},
		{"one of the fields", "{ value: int }", "{ value: 1 }", ""},
		{"a third field", "{ tag: str, value: int, more: int }", `{ tag: "a", value: 1, more: 2 }`, ""},
		{"inside another record", "{ inner: Tagged }", `{ inner: { tag: "a", value: 1 } }`, ""},
		{"inside a set", "Set[Tagged]", `Set({ tag: "a", value: 1 })`, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "pay.qnt")
			body := "module pay {\ntype Tagged = { tag: str, value: int }\nvar n: Tagged\ntype Action = Init | Go(" + tc.payload + ")\nvar last: Action\n" +
				"action init = all { n' = { tag: \"\", value: 0 }, last' = Init }\naction step = all { n' = n, last' = Go(" + tc.value + ") }\n}"
			if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
				t.Fatal(err)
			}
			_, _, err := Generate(Config{Spec: path, Package: "pay", ActionVar: "last"})
			if tc.want == "" {
				if err != nil {
					t.Error(err)
				}
			} else if err == nil || !strings.HasSuffix(err.Error(), tc.want) {
				t.Errorf("want an error that ends in %q, got %v", tc.want, err)
			}
		})
	}
}

func TestGenerateRejects(t *testing.T) {
	for _, tc := range []struct{ name, body, want, skip string }{
		{"anonymous action", `
			action init = n' = 0
			action inc = n' = n + 1
			action step = any { inc, n' = 0 }`,
			"bad.qnt:6:29: this branch of `any` in action step calls no named action", ""},
		{"conflicting pick types", `
			action init = n' = 0
			action inc = if (n > 0) { nondet x = Set(1).oneOf() n' = x }
			             else { nondet x = Set("a").oneOf() all { x != "", n' = 1 } }
			action step = inc`,
			"pick x has a different type on different paths", ""},
		{"clashing action names", `
			action init = n' = 0
			action add_one = n' = n + 1
			action addOne = n' = n + 1
			action step = any { add_one, addOne }`,
			"bad.qnt:5:11 and bad.qnt:6:11: actions add_one and addOne both need the Driver method AddOne; rename one of them", ""},
		{"action names that differ in capitals", `
			action init = n' = 0
			action foo = n' = n
			action Foo = n' = n
			action step = any { foo, Foo }`,
			"actions foo and Foo both need the Driver method Foo; rename one of them", ""},
		{"action name without letters", `
			action init = n' = 0
			action _1 = n' = n
			action step = any { _1 }`,
			"bad.qnt:5:11: action _1 has no Go counterpart; rename it", ""},
		{"action called state", `
			action init = n' = 0
			action state = n' = n
			action step = any { state }`,
			"bad.qnt:5:11: action state needs the Driver method State, but the generated file already declares State; rename the action", ""},
		{"action called run", `
			action init = n' = 0
			action run_ = n' = n
			action step = any { run_ }`,
			"action run_ needs the Driver method Run, but", ""},
		{"action with the name of a type", `
			type Job = str
			action init = n' = 0
			action job(j: Job): bool = all { j != "", n' = n }
			action step = any { { nondet j = Set("x").oneOf() job(j) } }`,
			"bad.qnt:6:11: action job needs the Driver method Job, but", ""},
		{"action with the name of a struct of picks", `
			action init = n' = 0
			action send = { nondet a = Set(1).oneOf() nondet b = Set(2).oneOf() n' = a + b }
			action sendPicks = n' = n
			action step = any { send, sendPicks }`,
			"action sendPicks needs the Driver method SendPicks, but", ""},
		{"nested picks, action with parameters", `
			var proc: str
			var key: str
			action init = all { n' = 0, proc' = "", key' = "" }
			action take(p: str): bool = { nondet k = Set("k1", "k2").oneOf() all { n' = n, proc' = p, key' = k } }
			action step = { nondet k = Set("a", "b").oneOf() take(k) }`,
			"bad.qnt:8:27 and bad.qnt:7:41: one step can make both of these nondet picks called k, and quint records only one of them.\n  Rename one of the two bindings", ""},
		{"nested picks, action without parameters", `
			action init = n' = 0
			action take = { nondet k = Set(1).oneOf() { nondet k = Set(2).oneOf() n' = k } }
			action step = any { take }`,
			"bad.qnt:5:27 and bad.qnt:5:55: one step", ""},
		{"nested picks, outer one made by step", `
			action init = n' = 0
			action take = { nondet k = Set(2).oneOf() n' = k }
			action step = { nondet k = Set(1).oneOf() all { k > 0, take } }`,
			"bad.qnt:6:27 and bad.qnt:5:27: one step", ""},
		{"picks side by side", `
			var m: int
			action init = all { n' = 0, m' = 0 }
			action take = all { { nondet k = Set(1).oneOf() n' = k }, { nondet k = Set(2).oneOf() m' = k } }
			action step = any { take }`,
			"bad.qnt:6:33 and bad.qnt:6:71: one step", ""},
		{"nested pick in init", `
			action init = { nondet k = Set(1).oneOf() { nondet k = Set(2).oneOf() n' = k } }
			action step = n' = n`,
			"bad.qnt:4:27 and bad.qnt:4:55: one step", ""},
		{"nested pick in an operand", `
			action init = n' = 0
			action wrap(act: bool): bool = act
			action take = { nondet k = Set(1).oneOf() wrap({ nondet k = Set(2).oneOf() n' = k }) }
			action step = any { take }`,
			"bad.qnt:6:27 and bad.qnt:6:60: one step", ""},
		{"one binding used twice", `
			var m: int
			action init = all { n' = 0, m' = 0 }
			action into(f: int => bool): bool = { nondet v = Set(1, 2).oneOf() f(v) }
			action take = all { into(x => n' = x), into(x => m' = x) }
			action step = any { take }`,
			"bad.qnt:6:49: one step can make the nondet pick v twice", ""},
		{"unusable map key", `
			var m: Set[int] -> int
			action init = all { n' = 0, m' = Map() }
			action step = all { n' = n, m' = m }`,
			"map key", ""},
		{"parameter of an open record type", `
			action init = n' = 0
			action putrec(r) = n' = r.a
			action step = any { { nondet r = Set({ a: 1 }).oneOf() putrec(r) } }`,
			"bad.qnt:5:18: action putrec, parameter r: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.\n" +
				"  Annotate r with a type that lists every field; quint then also needs the types of the other parameters and of the result:\n" +
				"    action putrec(r: R): bool", ""},
		{"parameter that contains an open record type", `
			action init = n' = 0
			action total(k, rs) = n' = rs.map(r => r.a).fold(k, (x, y) => x + y)
			action step = any { { nondet k = Set(1).oneOf() nondet rs = Set(Set({ a: 1 })).oneOf() total(k, rs) } }`,
			"bad.qnt:5:20: action total, parameter rs: quint knows", ""},
		{"pick of an open record type", `
			action init = n' = 0
			action from(rs) = { nondet r = rs.oneOf() n' = r.a }
			action go = from(Set({ a: 1 }))
			action step = any { go }`,
			"bad.qnt:5:31: action go, pick r: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.\n" +
				"  Annotate r with a type that lists every field:\n" +
				"    nondet r: R = <the set>", ""},
		{"state variable of an open record type", `
			var open: { a: int | t }
			action init = all { n' = 0, open' = { a: 1 } }
			action step = all { n' = n, open' = open }`,
			"bad.qnt:4:4: state variable open: quint knows only some fields of its record type, so gonnect-gen cannot generate a Go type.\n" +
				"  Annotate open in module bad with a type that lists every field", ""},
		{"type error in the spec", `
			action init = n' = "zero"
			action step = n' = n`,
			"quint typecheck", ""},
		{"unknown skipped variable", `
			var m: int
			action init = all { n' = 0, m' = 0 }
			action step = all { n' = n, m' = m }`,
			`"nope" is not a state variable that can be skipped; valid names: n, m`, "nope"},
		{"literal argument", `
			action init = n' = 0
			action add(by: int): bool = n' = n + by
			action step = any { add(10), { nondet by = Set(1).oneOf() add(by) } }`,
			"bad.qnt:6:28: action add, parameter by: 10 is not a nondet pick", ""},
		{"state expression as argument", `
			action init = n' = 0
			action add(by: int): bool = n' = n + by
			action step = any { add(n + 1) }`,
			"nondet by = Set(n + 1).oneOf()", ""},
		{"argument wrapped in another action", `
			action init = n' = 0
			action add(by: int): bool = n' = n + by
			action pass(x: int): bool = any { add(x) }
			action step = pass(n)`,
			"bad.qnt:7:23: action add, parameter by: n is not a nondet pick", ""},
		{"calls that a trace does not tell apart", `
			action init = n' = 0
			action sub(x: int, y: int): bool = n' = x - y
			action step = any {
				{ nondet a = Set(1).oneOf() nondet b = Set(2).oneOf() sub(a, b) },
				{ nondet a = Set(1).oneOf() nondet b = Set(2).oneOf() sub(b, a) },
			}`,
			"bad.qnt:7:63 and ", ""},
		{"operator as argument", `
			action init = n' = 0
			action callWith(f: int => bool): bool = f(1)
			action step = any { callWith(x => n' = x) }`,
			"action callWith, parameter f: x => n' = x is an operator", ""},
		{"argument hidden by an earlier pick", `
			action init = n' = 0
			action add(by: int): bool = n' = n + by
			action inner = any { { nondet a = Set(2).oneOf() add(a) } }
			action step = { nondet a = Set("x").oneOf() all { a != "", inner } }`,
			"bad.qnt:7:27 and bad.qnt:6:34: one step can make both of these nondet picks called a", ""},
		{"several actions in one branch", `
			var m: int
			action init = all { n' = 0, m' = 0 }
			action audit = m' = m + 1
			action inc = n' = n + 1
			action reset = n' = 0
			action step = any { all { audit, inc }, all { audit, reset } }`,
			"bad.qnt:9:37: traces call this step audit, but action inc changes the state outside of action audit, so the driver would not hear of it.\n" +
				"  Let the branch call one named action that makes all changes of the step, and pass it the picks that they use\n" +
				"bad.qnt:9:57: traces call this step audit, but action reset changes", ""},
		{"assignment beside the action", `
			var m: int
			action init = all { n' = 0, m' = 0 }
			action inc = n' = n + 1
			action step = any { all { inc, m' = m } }`,
			"bad.qnt:7:35: traces call this step inc, but the assignment to m changes the state outside of action inc", ""},
		{"changes around an inner any", `
			var m: int
			action init = all { n' = 0, m' = 0 }
			action a = m' = 1
			action b = m' = 2
			action both = all { n' = n + 1, any { a, b } }
			action step = any { both }`,
			"bad.qnt:8:24: traces call this step a, but the assignment to n changes", ""},
		{"changes by a wrapper of the action", `
			var m: int
			action init = all { n' = 0, m' = 0 }
			action add(by: int): bool = n' = n + by
			action wrap(f: int => bool, k: int): bool = all { f(k), m' = k }
			action step = any { { nondet a = Set(1).oneOf() wrap(add, a) } }`,
			"bad.qnt:7:60: traces call this step add, but the assignment to m changes", ""},
		{"pick that only another assignment uses", `
			var fees: int
			action init = all { n' = 0, fees' = 0 }
			action pay(amount: int): bool = n' = n + amount
			action step = any { { nondet amount = Set(1).oneOf() nondet fee = Set(1).oneOf() all { pay(amount), fees' = fees + fee } } }`,
			"traces call this step pay, but the assignment to fees changes", ""},
		{"pick that only another action uses", `
			var fees: int
			action init = all { n' = 0, fees' = 0 }
			action pay(amount: int): bool = n' = n + amount
			action charge(fee: int): bool = fees' = fees + fee
			action step = any { { nondet amount = Set(1).oneOf() nondet fee = Set(1).oneOf() all { pay(amount), charge(fee) } } }`,
			"traces call this step pay, but action charge changes", ""},
		{"action as a guard", `
			action init = n' = 0
			action ok = n < 9
			action inc = n' = n + 1
			action step = any { all { ok, inc } }`,
			"bad.qnt:7:34: traces call this step ok, which changes nothing, and do not mention action inc.\n  Declare ok with `val` or `def`", ""},
		{"action as a condition", `
			action init = n' = 0
			action ok = n < 9
			action inc = n' = n + 1
			action step = any { all { n > 3 or ok, inc } }`,
			"bad.qnt:7:39: action ok is used inside a condition or a value", ""},
		{"action passed to a def", `
			action init = n' = 0
			def call(f: int => bool, x: int): bool = f(x)
			action step = any { call(x => n' = x, 1) }`,
			"bad.qnt:6:34: n' = x is used inside a condition or a value", ""},
		{"pick in a def", `
			action init = n' = 0
			def coin = { nondet c = Set(1, 2).oneOf() c > 1 }
			action inc = all { coin, n' = n + 1 }
			action step = any { inc }`,
			"bad.qnt:5:24: the nondet pick c is made inside a condition or a value", ""},
		{"pick that short-circuit evaluation can leave out", `
			action init = n' = 0
			action inc = all { n > 2 or { nondet c = Set(1, 2).oneOf() c > 1 }, n' = n + 1 }
			action step = any { inc }`,
			"bad.qnt:5:41: the nondet pick c is made inside", ""},
		{"action defined around a pick", `
			action init = n' = 0
			action step = any { { nondet amount = Set(1).oneOf() nondet fee = Set(1).oneOf()
				action charge(a: int): bool = n' = n + a + fee
				charge(amount) } }`,
			"bad.qnt:6:12: action charge is defined inside another definition, so it can use values that its driver method does not receive", ""},
		{"step that chooses with if", `
			action init = n' = 0
			action inc = n' = n + 1
			action step = if (n > 3) n' = 0 else inc`,
			"bad.qnt:6:18: step chooses here without `any`, so traces record the name step for every alternative", ""},
		{"step that calls an action", `
			action init = n' = 0
			action inc = n' = n + 1
			action step = inc`,
			"bad.qnt:6:18: step calls action inc without `any`, so traces record the name step, and the driver would get no method for inc.\n" +
				"  Put the call, with its picks, into a branch: action step = any { inc }", ""},
		{"then in step", `
			action init = n' = 0
			action inc = n' = n + 1
			action step = any { inc.then(inc) }`,
			"bad.qnt:6:24: `then` belongs in a `run`", ""},
		{"reps in step", `
			action init = n' = 0
			action inc = n' = n + 1
			action step = any { 3.reps(_ => inc) }`,
			"bad.qnt:6:24: `reps` belongs in a `run`", ""},
		{"run in step", `
			action init = n' = 0
			action inc = n' = n + 1
			run twice = inc.then(inc)
			action step = any { twice }`,
			"bad.qnt:7:24: twice is a `run`", ""},
		{"nothing left to check", `
			action init = n' = 0
			action step = n' = n`,
			"no state variable to check", "n"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "bad.qnt")
			if err := os.WriteFile(path, []byte("module bad {\nvar n: int\n"+tc.body+"\n}"), 0o644); err != nil {
				t.Fatal(err)
			}
			cfg := Config{Spec: path, Package: "bad"}
			if tc.skip != "" {
				cfg.Skip = []string{tc.skip}
			}
			_, _, err := Generate(cfg)
			if err == nil {
				t.Fatalf("want an error containing %q", tc.want)
			}
			got := strings.ReplaceAll(err.Error(), filepath.Dir(path)+string(filepath.Separator), "")
			if !strings.Contains(got, tc.want) {
				t.Errorf("want an error containing %q, got %s", tc.want, got)
			}
		})
	}
}
