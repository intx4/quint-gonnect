package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// limits holds the modules that the specs of this file import.
const limits = `
module lib {
  var n: int
  var m: int
  action start = all { n' = 0, m' = 0 }
  action grow = all { n' = n + 1, m' = m + 1 }
  invariant low = m < 1000
}
module inst {
  const LIMIT: int
  var n: int
  var m: int
  action start = all { n' = 0, m' = 0 }
  action grow = all { n' = n + 1, m' = m + 1 }
  invariant low = m < LIMIT
  observation high = m > 2
}
module exports { import lib.* export lib.* }
module keeps { import lib.* }
`

// generateLimited generates code for module top, and returns the error without
// the directory of the spec.
func generateLimited(t *testing.T, body, actionVar string, skip ...string) (spec, problem string) {
	t.Helper()
	dir, err := filepath.EvalSymlinks(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	spec = filepath.Join(dir, "top.qnt")
	for path, content := range map[string]string{
		filepath.Join(dir, "lib.qnt"): limits,
		spec:                          "module top {\n" + body + "\n}\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	_, _, err = Generate(Config{Spec: spec, Out: filepath.Join(dir, "x/x.go"), Package: "x", ActionVar: actionVar, Skip: skip})
	if err != nil {
		problem = strings.ReplaceAll(err.Error(), dir+string(filepath.Separator), "")
	}
	return spec, problem
}

// TestSkippedReads checks which declarations keep a variable from being skipped.
func TestSkippedReads(t *testing.T) {
	const own = `type Action = Init | Grow
var n: int
var now: int
var store: str -> int
var last: Action
action init = all { n' = 0, now' = 0, store' = Map("a" -> 1), last' = Init }
action grow = all { n' = n + 1, now' = now + 1, store' = store, last' = Grow }
action step = any { grow }
`
	for _, tc := range []struct {
		name, body, actionVar string
		skip                  []string
		want                  string
	}{
		{"an invariant", own + "invariant early = now < 1000", "", []string{"now"},
			"top.qnt:10:11: invariant early reads now, which -skip leaves out of State, so the test would not hold the implementation to it.\n" +
				"  Take now out of -skip, or remove or rewrite the invariant"},
		{"an observation", own + "observation late = now > 2", "", []string{"now"},
			"top.qnt:10:13: observation late reads now, which -skip leaves out of State, so the test would not hold the implementation to it.\n" +
				"  Take now out of -skip, or remove or rewrite the observation"},
		{"through a def, two variables", own + "def isLive(k) = store.get(k) > now\ninvariant live = n > 5 or not(isLive(\"b\"))", "", []string{"now", "store"},
			"top.qnt:11:11: invariant live reads now, store, which -skip leaves out of State, so the test would not hold the implementation to it.\n" +
				"  Take now, store out of -skip, or remove or rewrite the invariant"},
		{"several declarations", own + "observation late = now > 2\ninvariant early = now < 1000\ninvariant small = n < 1000", "", []string{"now", "store"},
			"top.qnt:11:11: invariant early reads now, which -skip leaves out of State, so the test would not hold the implementation to it.\n" +
				"  Take now out of -skip, or remove or rewrite the invariant\n" +
				"top.qnt:10:13: observation late reads now, which -skip leaves out of State, so the test would not hold the implementation to it.\n" +
				"  Take now out of -skip, or remove or rewrite the observation"},
		{"a val", own + "val early = now < 1000\ninvariant small = n < 1000", "", []string{"now"}, ""},
		{"the action variable", own + "invariant known = last == Init or last == Grow", "last", nil, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if _, got := generateLimited(t, tc.body, tc.actionVar, tc.skip...); got != tc.want {
				t.Errorf("got\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}

// TestSkippedReadsMatchQuint checks, for each way to import an invariant that
// reads a skipped variable, that it is rejected exactly if plain `quint run`
// checks it.
func TestSkippedReadsMatchQuint(t *testing.T) {
	const actions = "\naction init = start\naction step = any { grow }"
	const qualified = "\naction init = p::start\naction step = any { p::grow }"
	for _, tc := range []struct{ name, body, skip, want string }{
		{"everything from a module", `import lib.* from "./lib"` + actions, "m", "low"},
		{"a single definition", `import lib.low from "./lib" import lib.start from "./lib" import lib.grow from "./lib"` + actions, "m", "low"},
		{"under a qualifier", `import lib as p from "./lib"` + qualified, "m", ""},
		{"exported by the main module", `import lib as p from "./lib" export p.*` + qualified, "m", "low"},
		{"exported by an import", `import exports.* from "./lib"` + actions, "m", "low"},
		{"not exported by an import", `import keeps.* from "./lib" import lib.start from "./lib" import lib.grow from "./lib"` + actions, "m", ""},
		{"an instance", `import inst(LIMIT = 500).* from "./lib"` + actions, "inst::m", "low"},
		{"an instance under a qualifier", `import inst(LIMIT = 500) as p from "./lib"` + qualified, "p::m", ""},
		{"an instance, referred to", `import inst(LIMIT = 500) as p from "./lib" invariant mine = p::low` + qualified, "p::m", "mine"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec, problem := generateLimited(t, tc.body, "", tc.skip)
			rejected := ""
			if m := regexp.MustCompile(`^\S+qnt:\d+:\d+: invariant (\w+) reads (top::)?` + tc.skip + `, which -skip`).FindStringSubmatch(problem); m != nil {
				rejected = m[1]
			}
			if rejected != tc.want || (problem == "") != (tc.want == "") {
				t.Errorf("rejected %q, want %q: %s", rejected, tc.want, problem)
			}
			out, err := exec.Command("quint", "run", spec, "--max-samples", "10").CombinedOutput()
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			checked := ""
			if m := regexp.MustCompile(`Checked invariants: (.*)`).FindStringSubmatch(string(out)); m != nil {
				checked = m[1]
			}
			if checked != tc.want {
				t.Errorf("quint run checks %q, want %q\n%s", checked, tc.want, out)
			}
		})
	}
}

// TestUnassignedVariables checks that init, step and every run have to give each
// variable a value.
func TestUnassignedVariables(t *testing.T) {
	const cure = "\n  Assign last in init and in every action, also where the value stays the same"
	message := func(at, root string) string {
		return "top.qnt:" + at + ": " + root + " never assigns last, so in traces the states after " + root +
			" have no value for last, and the test would have nothing to compare." + cure
	}
	const vars = "type Action = Init | Grow\nvar n: int\nvar last: int\nvar act: Action\n"
	for _, tc := range []struct{ name, body, actionVar, skip, want string }{
		{"by step", "var n: int\nvar last: int\naction init = all { n' = 0, last' = 7 }\naction grow = n' = n + 1\naction step = any { grow }",
			"", "", message("6:8", "step")},
		{"by init", "var n: int\nvar last: int\naction init = n' = 0\naction grow = all { n' = n + 1, last' = 7 }\naction step = any { grow }",
			"", "", message("4:8", "init")},
		{"only read", "var n: int\nvar last: int\naction init = n' = 0\naction grow = all { last > 0, n' = n + 1 }\naction step = any { grow }",
			"", "", message("4:8", "init") + "\n" + message("6:8", "step")},
		{"skipped", "var n: int\nvar last: int\naction init = all { n' = 0, last' = 7 }\naction grow = n' = n + 1\naction step = any { grow }",
			"", "last", ""},
		{"by a run", vars + "action init = all { n' = 0, last' = 7, act' = Init }\naction grow = all { n' = n + 1, last' = last, act' = Grow }\naction step = any { grow }\n" +
			"run shortTest = all { n' = 0, act' = Init }.then(all { n' = n + 1, act' = Grow })\nrun pureTest = assert(1 + 1 == 2)",
			"act", "", message("9:5", "shortTest")},
		{"in one of two instances", "import inst(LIMIT = 500) as a from \"./lib\"\nimport inst(LIMIT = 600) as b from \"./lib\"\n" +
			"action init = all { a::start, b::start }\naction grow = a::grow\naction step = any { grow }",
			"", "", "top.qnt:6:8: step never assigns b::n, b::m, so in traces the states after step have no value for b::n, b::m, and the test would have nothing to compare.\n" +
				"  Assign b::n, b::m in init and in every action, also where the value stays the same"},
		{"assigned through operators", "var n: int\nvar last: int\naction both(f: int => bool, g: int => bool): bool = all { f(1), g(2) }\n" +
			"action keep(v: int): bool = last' = v\naction init = both(x => n' = x, keep)\naction grow = both(keep, x => n' = x)\naction step = any { grow }",
			"", "", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var skip []string
			if tc.skip != "" {
				skip = []string{tc.skip}
			}
			if _, got := generateLimited(t, tc.body, tc.actionVar, skip...); got != tc.want {
				t.Errorf("got\n%s\nwant\n%s", got, tc.want)
			}
		})
	}
}
