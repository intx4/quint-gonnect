package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"runtime"
	"slices"
	"strings"
	"sync"

	"github.com/intx4/quint-gonnect/internal/gen"
	"github.com/intx4/quint-gonnect/internal/quint"
	"github.com/intx4/quint-gonnect/replay"
)

//go:embed specs
var embedded embed.FS

// module is a module of an embedded spec.
type module struct{ file, name string }

// check returns what quint did instead of what gonnect relies on.
type check func(*lab) error

// lab is where the checks run: a temporary directory with the embedded specs.
type lab struct {
	ctx     context.Context
	specs   string
	out     string // each call of quint gets a directory of its own in it
	version string
}

func newLab(ctx context.Context, dir, version string) (*lab, error) {
	// Quint resolves links in the paths that it reports.
	dir, err := filepath.EvalSymlinks(dir)
	if err != nil {
		return nil, err
	}
	specs, err := fs.Sub(embedded, "specs")
	if err != nil {
		return nil, err
	}
	l := &lab{ctx: ctx, specs: filepath.Join(dir, "specs"), out: filepath.Join(dir, "out"), version: version}
	if err := errors.Join(os.CopyFS(l.specs, specs), os.Mkdir(l.out, 0o755)); err != nil {
		return nil, err
	}
	// The first run of a new quint can download its evaluator, which the parallel
	// checks should find in place.
	if _, printed, err := l.traces(module{"steps", "endless"}, "run", "--max-samples", "1"); err != nil {
		return nil, fmt.Errorf("quint cannot run a simple spec: %w\n%s", err, printed)
	}
	return l, nil
}

// checkAll returns the problem of each case, or nil.
func (l *lab) checkAll(cases []smokeCase) []error {
	problems := make([]error, len(cases))
	slots := make(chan struct{}, min(runtime.NumCPU(), 8))
	var wg sync.WaitGroup
	for i, c := range cases {
		wg.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			problems[i] = l.check(c)
		})
	}
	wg.Wait()
	return problems
}

func (l *lab) check(c smokeCase) error {
	paths := strings.NewReplacer(l.specs+string(filepath.Separator), "", l.out+string(filepath.Separator), "")
	for _, check := range c.checks {
		if err := check(l); err != nil {
			return errors.New(shorten(paths.Replace(err.Error())))
		}
	}
	return nil
}

// shorten keeps the start of a message, since quint can explain at length.
func shorten(text string) string {
	lines := slices.DeleteFunc(strings.Split(text, "\n"), func(line string) bool { return strings.TrimSpace(line) == "" })
	if len(lines) > 8 {
		lines = append(lines[:8], "...")
	}
	return strings.Join(lines, "\n")
}

func (l *lab) spec(m module, seed string) quint.Spec {
	return quint.Spec{Dir: l.specs, Path: m.file + ".qnt", Main: m.name, Seed: seed}
}

func (l *lab) traces(m module, command string, args ...string) (files []string, printed string, err error) {
	dir, err := os.MkdirTemp(l.out, "")
	if err != nil {
		return nil, "", err
	}
	return l.spec(m, "0x1").Traces(l.ctx, dir, command, args...)
}

// simulate generates traces as a test run does.
func (l *lab) simulate(m module, args ...string) ([]string, error) {
	args = append([]string{"--mbt", "--n-traces", "20", "--max-samples", "20"}, args...)
	files, printed, err := l.traces(m, "run", args...)
	if err != nil {
		return nil, fmt.Errorf("%w\n%s", err, printed)
	}
	return files, nil
}

// abc has the picks of most specs, and n their state.
type (
	abc struct {
		A *int `itf:"a,optional"`
		B *int `itf:"b,optional"`
		C *int `itf:"c,optional"`
	}
	n struct {
		N int `itf:"n"`
	}
)

// steps checks which different steps the traces of a module have, in any order. P
// has the picks, and S exactly the variables, by their names in traces.
func steps[P, S any](m module, args []string, want ...string) check {
	return stepsWith[P, S](nil, m, args, want...)
}

func stepsWith[P, S any](sums []replay.Sum, m module, args []string, want ...string) check {
	return func(l *lab) error {
		files, err := l.simulate(m, args...)
		if err != nil {
			return err
		}
		var got []string
		for _, file := range files {
			trace, err := read[P, S](file, "", sums...)
			if err != nil {
				return err
			}
			got = append(got, trace...)
		}
		slices.Sort(got)
		return compare("steps of "+m.name, slices.Compact(got), slices.Sorted(slices.Values(want)))
	}
}

// read decodes a trace as a replay does, and writes each step as
// `action pick=value | variable=value`.
func read[P, S any](file, actionVar string, sums ...replay.Sum) ([]string, error) {
	trace, err := replay.ReadTrace[P, S](file, actionVar, sums...)
	if err != nil {
		return nil, fmt.Errorf("gonnect cannot read the trace: %w", err)
	}
	var out []string
	for _, s := range trace {
		out = append(out, s.Action+show(reflect.ValueOf(s.Picks))+" |"+show(reflect.ValueOf(s.State)))
	}
	return out, nil
}

func show(fields reflect.Value) string {
	var b strings.Builder
	for i := range fields.NumField() {
		name, _, _ := strings.Cut(fields.Type().Field(i).Tag.Get("itf"), ",")
		if v := reflect.Indirect(fields.Field(i)); v.IsValid() {
			fmt.Fprintf(&b, " %s=%v", name, v)
		}
	}
	return b.String()
}

func compare(what string, got, want []string) error {
	if slices.Equal(got, want) {
		return nil
	}
	return fmt.Errorf("%s: got  %s\nwant %s", what, strings.Join(got, "; "), strings.Join(want, "; "))
}

// generate runs the generator on a module.
func (l *lab) generate(m module, cfg gen.Config) (string, error) {
	cfg.Spec = filepath.Join(l.specs, m.file+".qnt")
	cfg.Main = m.name
	cfg.Out, cfg.Package = filepath.Join(l.specs, "x", "x.go"), "x"
	cfg.Quint = l.version
	code, _, err := gen.Generate(cfg)
	return string(code), err
}

// generates checks parts of the generated code. The amount of white space does
// not count.
func generates(m module, cfg gen.Config, want ...string) check {
	return func(l *lab) error {
		code, err := l.generate(m, cfg)
		if err != nil {
			return fmt.Errorf("gonnect-gen fails: %w", err)
		}
		code = strings.Join(strings.Fields(code), " ")
		for _, w := range want {
			if !strings.Contains(code, w) {
				return fmt.Errorf("gonnect-gen reads module %s differently, so the generated code lacks: %s", m.name, w)
			}
		}
		return nil
	}
}

// refuses checks the message of the generator for a spec that it has to reject.
func refuses(m module, want string) check {
	return func(l *lab) error {
		_, err := l.generate(m, gen.Config{})
		if err == nil {
			return fmt.Errorf("accepts module %s, and gonnect-gen with it, without the error: %s", m.name, want)
		}
		if got := strings.ReplaceAll(err.Error(), l.specs+string(filepath.Separator), ""); !strings.Contains(got, want) {
			return fmt.Errorf("gonnect-gen says: %s\nwithout: %s", got, want)
		}
		return nil
	}
}

// violates checks how `quint run` reports the broken invariant called low, and
// that it goes on without it.
func violates(m module) check {
	return func(l *lab) error {
		if err := l.fails(m, []string{"low"}, quint.Violation); err != nil {
			return err
		}
		_, err := l.simulate(m, "--no-invariant")
		return err
	}
}

// fails checks that a simulation fails, the invariants that quint prints, and its
// verdict.
func (l *lab) fails(m module, invariants []string, verdict string, args ...string) error {
	args = append([]string{"--mbt", "--max-samples", "20"}, args...)
	_, printed, err := l.traces(m, "run", args...)
	if err == nil {
		return fmt.Errorf("quint run succeeds on module %s, want the verdict %q", m.name, verdict)
	}
	dir, err := os.MkdirTemp(l.out, "")
	if err != nil {
		return err
	}
	if got := l.spec(m, "0x1").Verdict(l.ctx, dir, args...); got != verdict {
		return fmt.Errorf("the JSON verdict on module %s is %q, want %q\n%s", m.name, got, verdict, printed)
	}
	return compare("broken invariants printed for "+m.name, quint.Violated(printed), invariants)
}
