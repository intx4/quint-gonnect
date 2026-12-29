package gen

import (
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// observed holds the modules that TestObservationsMatchQuint imports.
const observed = `
module lib {
  var n: int
  action start = n' = 0
  action grow = { nondet by = 1.to(3).oneOf() n' = n + by }
  observation big = n > 5
  observation huge = n > 6
}
module inst {
  const LIMIT: int
  var m: int
  action start = m' = 0
  action grow = { nondet by = 1.to(3).oneOf() m' = m + by }
  observation over = m > LIMIT
}
module exports { import lib.* export lib.* observation some = n > 2 }
module exportsQualified { import lib.* export lib }
module keeps { import lib.* observation some = n > 2 }
`

var observationNamesField = regexp.MustCompile(`(?m)^\tObservations: +\[\]string\{(.*)\},$`)

func generateObserved(t *testing.T, body string) (spec, code string, notes []string, err error) {
	t.Helper()
	dir := t.TempDir()
	spec = filepath.Join(dir, "top.qnt")
	for path, content := range map[string]string{
		filepath.Join(dir, "lib.qnt"): observed,
		spec:                          "module top {\n" + body + "\n}\n",
	} {
		if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	out, notes, err := Generate(Config{Spec: spec, Out: filepath.Join(dir, "x/x.go"), Package: "x"})
	return spec, string(out), notes, err
}

// TestObservationsMatchQuint compares the generated names with those that plain
// `quint run` reports as observed.
func TestObservationsMatchQuint(t *testing.T) {
	const actions = "\naction init = start\naction step = any { grow }"
	const qualified = "\naction init = p::start\naction step = any { p::grow }"
	for _, tc := range []struct {
		name, body, want string
		leftOut          []string // named in notes
	}{
		{"none", `import lib as p from "./lib" action init = p::start action step = any { p::grow }`, "", []string{"p::big", "p::huge"}},
		{"own", "var n: int\naction init = n' = 0\naction grow = n' = n + 1\naction step = any { grow }\nobservation _x = n > 1\nobservation constructor = n > 2",
			`"_x", "constructor"`, nil},
		{"everything from a module", `import lib.* from "./lib"` + actions, `"big", "huge"`, nil},
		{"single definitions", `import lib.big from "./lib" import lib.start from "./lib" import lib.grow from "./lib"` + actions, `"big"`, []string{"huge"}},
		{"under the module's own name", `import lib from "./lib"
			action init = lib::start
			action step = any { lib::grow }`, "", []string{"lib::big", "lib::huge"}},
		{"renamed", `import lib as p from "./lib"
			observation mine = p::big` + qualified, `"mine"`, []string{"p::huge"}},
		{"exported by the main module", `import lib as p from "./lib" export p.*` + qualified, `"big", "huge"`, nil},
		{"exported by an import", `import exports.* from "./lib"` + actions, `"big", "huge", "some"`, nil},
		{"exported under a qualifier", `import exportsQualified.* from "./lib"
			action init = lib::start
			action step = any { lib::grow }`, "", []string{"big", "huge"}},
		{"not exported by an import", `import keeps.* from "./lib" import lib.start from "./lib" import lib.grow from "./lib"` + actions, `"some"`, []string{"big", "huge"}},
		{"an instance", `import inst(LIMIT = 5).* from "./lib"` + actions, `"over"`, nil},
		{"an instance under a qualifier", `import inst(LIMIT = 5) as p from "./lib"` + qualified, "", []string{"p::over"}},
		{"two instances", `import inst(LIMIT = 5).* from "./lib" import inst(LIMIT = 9) as h from "./lib"` + actions, `"over"`, []string{"h::over"}},
		{"two instances, one referred to", `import inst(LIMIT = 5) as p from "./lib" import inst(LIMIT = 9) as h from "./lib"
			observation pOver = p::over
			action init = all { p::start, h::start }
			action step = any { grow }
			action grow = all { p::grow, h::m' = h::m }`, `"pOver"`, []string{"h::over"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			spec, code, notes, err := generateObserved(t, tc.body)
			if err != nil {
				t.Fatal(err)
			}
			got := ""
			if m := observationNamesField.FindStringSubmatch(code); m != nil {
				got = m[1]
			}
			if got != tc.want {
				t.Errorf("generated %s, want %s", got, tc.want)
			}
			out, err := exec.Command("quint", "run", spec, "--max-samples", "10").CombinedOutput()
			if err != nil {
				t.Fatalf("%v\n%s", err, out)
			}
			var reported []string
			for _, m := range regexp.MustCompile(`(?m)^(\S+) was observed in`).FindAllStringSubmatch(string(out), -1) {
				reported = append(reported, `"`+m[1]+`"`)
			}
			slices.Sort(reported)
			if r := strings.Join(reported, ", "); r != tc.want {
				t.Errorf("quint run reports %s, want %s", r, tc.want)
			}
			var leftOut []string
			for _, note := range notes {
				if m := regexp.MustCompile(`qnt:\d+:\d+: a run does not look for observation (\S+), because module top`).FindStringSubmatch(note); m != nil {
					leftOut = append(leftOut, m[1])
				}
			}
			if !slices.Equal(leftOut, tc.leftOut) {
				t.Errorf("notes name %q, want %q", leftOut, tc.leftOut)
			}
		})
	}
}

func TestObservationsRejected(t *testing.T) {
	const own = "var n: int\nvar idle: int\naction init = n' = 0\naction grow = n' = n + 1\naction step = any { grow }\n"
	for name, tc := range map[string]struct{ body, want string }{
		"qualified name": {own + "observation a::b = n > 1",
			"top.qnt:7:13: quint does not look for observation a::b, because its name contains `::`; rename it"},
		"variable that no action sets": {own + "val late = idle > 3\nobservation late2 = late",
			"top.qnt:8:13: observation late2 reads variable idle, which no action sets, so quint cannot evaluate it; set the variable"},
	} {
		t.Run(name, func(t *testing.T) {
			_, _, _, err := generateObserved(t, tc.body)
			if err == nil || !strings.Contains(err.Error(), tc.want) {
				t.Errorf("want an error with %q, got %v", tc.want, err)
			}
		})
	}
}
