package replay

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math/rand/v2"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/intx4/quint-gonnect/internal/quint"
	"github.com/intx4/quint-gonnect/internal/quintversion"
)

// session is what one Run or RunTest keeps between its traces.
type session struct {
	spec      Spec
	dir       string // absolute directory of the generated code
	quint     quint.Spec
	installed string // version of quint
	reproduce string // how to generate the same traces again
	versions  string
	corpus    string // directory of saved traces; empty if there is none
	steps     int    // replayed so far
	violated  bool   // the spec breaks an invariant of its own
	replaying bool   // see subtest
}

// newSession fails the test if the generated code is stale or quint is missing.
// It logs the seed before any driver code runs, so that a crash cannot lose it.
func newSession(t *testing.T, spec Spec, seed string) *session {
	t.Helper()
	dir := spec.dir(t)
	root := filepath.Join(dir, filepath.FromSlash(spec.Root))
	spec.checkFresh(t, root)
	installed, err := quint.Version(t.Context())
	if errors.Is(err, exec.ErrNotFound) {
		t.Fatalf("quint is not installed or not on the PATH, so nothing can be replayed: %v", err)
	}
	if err != nil {
		t.Fatal(err)
	}
	seed = cmp.Or(os.Getenv("QUINT_SEED"), seed, fmt.Sprintf("0x%x", rand.Uint32()))
	s := &session{
		spec:      spec,
		dir:       dir,
		quint:     quint.Spec{Dir: root, Path: spec.Path, Main: spec.Main, Seed: seed},
		installed: installed,
		reproduce: fmt.Sprintf("reproduce with QUINT_SEED=%s go test -run '^%s$'", seed, t.Name()),
		versions:  "quint " + installed,
	}
	if spec.Quint != "" && spec.Quint != installed {
		s.versions = fmt.Sprintf("installed quint %s differs from quint %s, which the Go code was generated with", installed, spec.Quint)
		t.Log(s.versions)
	}
	if !quintversion.Supports(installed) {
		t.Logf("gonnect supports quint %s, not the installed quint %s; to check yours, run: %s",
			quintversion.Supported, installed, quintversion.SmokeCommand)
	}
	t.Log(s.reproduce)
	return s
}

// requireReplay fails a test that would pass without having checked anything.
func (s *session) requireReplay(t *testing.T) {
	t.Helper()
	if s.steps == 0 && !t.Failed() {
		t.Fatal("no step was replayed; does the -run or -skip flag of go test exclude every trace?")
	}
}

// subtest runs f in a subtest that must end before subtest returns. A subtest
// that calls t.Parallel pauses until the test itself has returned, when nobody
// reads its result any more. It then finds replaying false, and stopIfPaused ends it.
func (s *session) subtest(t *testing.T, name string, f func(*testing.T)) bool {
	t.Helper()
	pass := t.Run(name, func(t *testing.T) {
		s.replaying = true
		defer func() { s.replaying = false }()
		f(t)
	})
	if s.replaying {
		s.replaying = false
		t.Fatalf("%s: t.Parallel in newDriver or in a driver method is not supported, because traces are replayed one at a time\n"+
			"call t.Parallel in the test itself, before the replay starts", name)
	}
	return pass
}

// stopIfPaused ends a subtest that subtest has given up on.
func (s *session) stopIfPaused(t *testing.T) {
	if !s.replaying {
		t.SkipNow()
	}
}

// simulate runs `quint run` and returns the trace files. There are none only if
// args ask for an observation that quint did not reach. A violated invariant fails
// the test, but the traces are still generated.
func (s *session) simulate(t *testing.T, args []string) []string {
	t.Helper()
	if s.violated {
		args = append(slices.Clone(args), "--no-invariant")
	}
	files, out, err := s.traces(t, "run", args...)
	if err == nil {
		return files
	}
	if m := unknownToQuint.FindStringSubmatch(out); m != nil {
		t.Fatalf("the installed quint %s does not know `%s` declarations, which the spec has; upgrade quint\n%s", s.installed, m[1]+m[2], out)
	}
	if s.violated && strings.Contains(out, "Unknown argument") {
		t.Fatalf("the installed quint %s does not accept --no-invariant, which is needed to replay a spec "+
			"that violates an invariant; upgrade quint, or fix the spec\n%s", s.installed, out)
	}
	switch verdict := s.quint.Verdict(t.Context(), t.TempDir(), args...); {
	case verdict == quint.NotObserved:
		return nil
	case verdict != quint.Violation || s.violated:
		t.Fatalf("%v\n%s", err, out)
	}
	t.Errorf("SPEC INVARIANT VIOLATED%s\n"+
		"The spec breaks its own invariant, whatever the implementation does. Fix the spec first.\n"+
		"seed %s, %s\n"+
		"Replay goes on without the invariant, to report the failures of the implementation as well.",
		violated(out), s.quint.Seed, s.versions)
	s.violated = true
	return s.simulate(t, args)
}

func (s *session) test(t *testing.T, name string) []string {
	t.Helper()
	files, out, err := s.traces(t, "test", "--match", "^"+name+"$", "--max-samples", "1")
	if err != nil {
		t.Fatalf("%v\n%s", err, out)
	}
	return files
}

// endsWithoutState says whether the last state of a trace has no variables.
// `quint test` writes such a state for a step that failed as .fail() expects.
func endsWithoutState(t *testing.T, file string) bool {
	t.Helper()
	content, err := os.ReadFile(file)
	if err != nil {
		t.Fatal(err)
	}
	var trace struct{ States []map[string]json.RawMessage }
	if err := json.Unmarshal(content, &trace); err != nil {
		t.Fatalf("parse %s: %v", file, err)
	}
	if len(trace.States) == 0 {
		return false
	}
	last := trace.States[len(trace.States)-1]
	delete(last, "#meta")
	return len(last) == 0
}

// traces generates traces into a directory of their own. If err is not nil, out
// is what quint printed.
func (s *session) traces(t *testing.T, command string, args ...string) (files []string, out string, err error) {
	t.Helper()
	files, out, err = s.quint.Traces(t.Context(), t.TempDir(), command, args...)
	if errors.Is(err, quint.ErrNoTrace) {
		t.Fatalf("%v\n%s", err, out)
	}
	return files, out, err
}

// unknownToQuint matches the messages of a quint older than the declarations. The
// spec itself is correct, since the generator read it.
var unknownToQuint = regexp.MustCompile(`(?:Unknown argument: |input ')(observation)|input '(invariant)'`)

// violated names the broken invariants, if quint printed them.
func violated(out string) string {
	names := quint.Violated(out)
	if len(names) == 0 {
		return ""
	}
	return ": " + strings.Join(names, ", ")
}

const traceSuffix = ".itf.json"

// corpusDir is dir if the user set one. Otherwise the traces of a test live
// beside the generated code of its spec, so that two specs never share them.
// The result is relative to the working directory where that is possible,
// which keeps the messages short.
func (s *session) corpusDir(t *testing.T, dir string) string {
	if dir != "" {
		return filepath.Clean(dir)
	}
	abs := filepath.Join(s.dir, "testdata", filepath.FromSlash(t.Name()))
	if wd, err := os.Getwd(); err == nil {
		if rel, err := filepath.Rel(wd, abs); err == nil {
			return rel
		}
	}
	return abs
}

func savedTraces(t *testing.T, dir string) []string {
	t.Helper()
	if dir == "" {
		return nil
	}
	entries, err := os.ReadDir(dir) // sorted by name
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("read the saved traces: %v", err)
	}
	var files []string
	for _, e := range entries {
		if !e.IsDir() && strings.HasSuffix(e.Name(), traceSuffix) {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files
}

func traceName(file string) string { return strings.TrimSuffix(filepath.Base(file), traceSuffix) }

func (s *session) save(t *testing.T, name, file string) {
	t.Helper()
	content, err := os.ReadFile(file)
	if err == nil {
		err = os.MkdirAll(s.corpus, 0o755)
	}
	var path string
	if err == nil {
		path, err = writeTrace(filepath.Join(s.corpus, fmt.Sprintf("seed_%s_%s", s.quint.Seed, name)), content)
	}
	if err != nil {
		t.Errorf("save the failing trace: %v", err)
		return
	}
	t.Logf("failing trace saved to %s; the next runs replay it first", path)
}

// writeTrace writes a trace to base.itf.json and returns the path. The same seed
// gives another trace after a change of the spec or of the options, so a file
// that holds a different trace stays, and the new one goes to base_2.itf.json,
// base_3.itf.json and so on.
func writeTrace(base string, content []byte) (string, error) {
	path := base + traceSuffix
	for n := 2; ; n++ {
		f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
		if err == nil {
			_, err = f.Write(content)
			return path, errors.Join(err, f.Close())
		}
		if !errors.Is(err, fs.ErrExist) {
			return "", err
		}
		old, err := os.ReadFile(path)
		if err != nil {
			return "", err
		}
		if sameTrace(old, content) {
			return path, nil
		}
		path = fmt.Sprintf("%s_%d%s", base, n, traceSuffix)
	}
}

// sameTrace compares the states of two trace files. The files also hold the time
// at which quint wrote them.
func sameTrace(a, b []byte) bool {
	var x, y struct{ States json.RawMessage }
	return json.Unmarshal(a, &x) == nil && json.Unmarshal(b, &y) == nil && bytes.Equal(x.States, y.States)
}
