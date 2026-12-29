// Package replay replays traces of a Quint spec on a driver. The code that
// gonnect-gen generates calls it, and that is the recommended way to use it. If
// the generator rejects a spec, build the table of actions by hand with SpecFile,
// NewTable, Table.On and Table.Run, and describe sum types with SumOf. These
// stay compatible.
package replay

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"maps"
	"reflect"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
)

// Spec is what the generator learned about a Quint spec.
type Spec struct {
	File             string            // the generated file, from CallerFile
	Root             string            // where the generator ran, relative to the directory of File
	Path             string            // relative to Root, like the paths in Sources and Directive
	Sources          map[string]string // SHA-256 of Path and of the files it imports
	Main, Init, Step string            // empty means Quint's default
	ActionVar        string            // variable recording the action, instead of Quint's mbt metadata
	Skipped          []string          // variables that S leaves out on purpose
	Observations     []string          // each run replays a trace that reaches each of them
	Directive        Directive
	Sums             []Sum
	Quint            string // version of quint that the generator used

	byHand bool // from SpecFile, so no generator read the spec
}

// Directive is the go:generate line that produced the code. It carries the
// generator's flags. It is empty when the generator was run by hand. Used by
// generated code; may change with the generator.
type Directive struct{ File, Line string }

// CallerFile returns the path of the source file that calls it, as the compiler
// saw it. See Spec.dir. Used by generated code; may change with the generator.
func CallerFile() string {
	_, file, _, _ := runtime.Caller(1)
	return file
}

// SpecFile describes the Quint spec at path for a table whose actions are added
// by hand with On, without generated code. The path is relative to the source
// file that calls SpecFile. The other fields of Spec are optional. Set
// Observations to the names of the observations that the spec declares: nothing
// else tells Run about them.
func SpecFile(path string) Spec {
	_, file, _, _ := runtime.Caller(1)
	return Spec{File: file, Path: path, byHand: true}
}

// Sum maps the variants of a Quint sum type to the Go types implementing it.
// Used by generated code; may change with the generator.
type Sum struct {
	iface    reflect.Type
	variants map[string]reflect.Type
}

// SumOf describes the sum type I, given a zero value of each variant. A table
// built by hand lists the result in Spec.Sums for each sum type whose variants
// carry a payload.
func SumOf[I any](variants map[string]I) Sum {
	s := Sum{iface: reflect.TypeFor[I](), variants: map[string]reflect.Type{}}
	for tag, v := range variants {
		s.variants[tag] = reflect.TypeOf(v)
	}
	return s
}

// BaseDriver is the part that all generated Driver interfaces share. S is the
// generated State.
type BaseDriver[S any] interface {
	State(context.Context) (S, error)
}

// Table says how to replay each action of a spec on a driver D, whose state S has
// the shape of the spec state.
type Table[D BaseDriver[S], S any] struct {
	spec      Spec
	newDriver func(*testing.T) D
	dec       decoder
	handlers  map[string]handler[D]
	actions   []string // the keys of handlers, in spec order
}

// handler decodes the picks of a step into a call on the driver.
type handler[D any] func(picks map[string]any) (call[D], error)

type call[D any] struct {
	text string
	run  func(context.Context, D) error
}

// CallSite says how a step made through one way of calling an action turns into
// arguments of its driver method. Quint records nondet picks, not arguments.
// Used by generated code; may change with the generator.
type CallSite struct {
	Picks []string          // exactly the picks that such a step makes
	Args  map[string]string // method argument -> pick that holds its value
}

// arguments finds the call site that made the picks of a step.
func arguments(sites []CallSite, picks map[string]any) (map[string]any, error) {
	made := slices.Sorted(maps.Keys(picks))
	for _, site := range sites {
		if !slices.Equal(site.Picks, made) {
			continue
		}
		args := map[string]any{}
		for arg, pick := range site.Args {
			args[arg] = picks[pick]
		}
		return args, nil
	}
	return nil, fmt.Errorf("gonnect-gen found no call of this action that picks exactly {%s}", strings.Join(made, ", "))
}

// step is one state of a trace, with the call that must lead to it.
type step[D, S any] struct {
	action string
	call   call[D]
	state  S
}

// NewTable returns a table without actions.
func NewTable[D BaseDriver[S], S any](spec Spec, newDriver func(t *testing.T) D) *Table[D, S] {
	return &Table[D, S]{
		spec:      spec,
		newDriver: newDriver,
		dec:       newDecoder(spec.Sums),
		handlers:  map[string]handler[D]{},
	}
}

// On adds an action that a trace can contain. P is a struct with a field for each
// pick, named by its `itf` tag; a field tagged `optional` is a pointer left nil
// when the step did not make that pick. An action with parameters also has call
// sites; the fields of P are then the arguments that they define. On panics if
// the action was already added.
func (m *Table[D, S]) On[P any](action string, h func(D, context.Context, P) error, sites ...CallSite) {
	if _, ok := m.handlers[action]; ok {
		panic(fmt.Sprintf("replay: On was called twice for the action %q", action))
	}
	m.actions = append(m.actions, action)
	m.handlers[action] = func(raw map[string]any) (call[D], error) {
		if len(sites) > 0 {
			var err error
			if raw, err = arguments(sites, raw); err != nil {
				return call[D]{}, err
			}
		}
		var picks P
		v := reflect.ValueOf(&picks).Elem()
		if err := m.dec.record(raw, v); err != nil {
			return call[D]{}, fmt.Errorf("picks: %w", err)
		}
		return call[D]{
			text: action + "(" + formatFields(v) + ")",
			run:  func(ctx context.Context, d D) error { return h(d, ctx, picks) },
		}, nil
	}
}

// Run replays the saved traces, then simulates the spec with `quint run` and
// replays each new trace, then does the same with a trace for each observation.
// Every trace gets a fresh driver and a subtest. Run stops at the first new trace
// that fails, and saves it.
func (m *Table[D, S]) Run(t *testing.T, opts gonnect.RunOptions) {
	t.Helper()
	s := newSession(t, m.spec, opts.Seed)
	if m.spec.byHand && len(m.spec.Observations) == 0 && !opts.NoObservations {
		t.Log("if the spec declares observations, they are not checked, because the table was built with SpecFile; " +
			"to check them, set their names in the Observations field of the Spec")
	}
	if !opts.NoSavedTraces {
		s.corpus = s.corpusDir(t, opts.TraceDir)
	}
	if !m.replaySaved(t, s) {
		t.Log("no new traces were generated, because a saved trace failed; fix that failure first")
		return
	}

	args := []string{"--mbt"}
	if opts.MaxSteps != 0 {
		args = append(args, "--max-steps", strconv.Itoa(opts.MaxSteps))
	}
	if m.spec.Init != "" {
		args = append(args, "--init", m.spec.Init)
	}
	if m.spec.Step != "" {
		args = append(args, "--step", m.spec.Step)
	}
	n := strconv.Itoa(cmp.Or(opts.Traces, 100))
	traces := m.load(t, s.simulate(t, append(slices.Clone(args), "--n-traces", n, "--max-samples", n)))
	pass := m.replay(t, s, traces)
	if !opts.NoObservations {
		traces = append(traces, m.observe(t, s, args, opts, pass)...)
	}
	if unexercised := m.unexercised(traces); len(unexercised) > 0 && !opts.AllowUnexercised {
		t.Errorf("no trace reached these actions, so their driver methods are untested: %s\n"+
			"raise RunOptions.Traces or MaxSteps, or set AllowUnexercised", strings.Join(unexercised, ", "))
	}
	s.requireReplay(t)
}

// observe replays, for each observation of the spec, a trace that reaches it. It
// returns these traces. Pass says whether the traces before them passed.
func (m *Table[D, S]) observe(t *testing.T, s *session, args []string, opts gonnect.RunOptions, pass bool) []trace[D, S] {
	t.Helper()
	samples := cmp.Or(opts.ObservationSamples, 10000)
	var traces []trace[D, S]
	for i, name := range m.spec.Observations {
		if !pass {
			t.Logf("no trace was generated for these observations, because an earlier trace failed: %s; fix that failure first",
				strings.Join(m.spec.Observations[i:], ", "))
			break
		}
		// Given several observations, quint stops at the first trace that reaches any of them.
		files := s.simulate(t, append(slices.Clone(args), "--observation", name, "--max-samples", strconv.Itoa(samples)))
		if len(files) == 0 {
			steps := "of quint's default length"
			if opts.MaxSteps != 0 {
				steps = fmt.Sprintf("of at most %d steps", opts.MaxSteps)
			}
			t.Errorf("OBSERVATION NOT REACHED: %s\n"+
				"Quint tried %d traces %s, and none reached it, so the implementation was not tested there.\n"+
				"This is a problem of the spec or of the options, not of the implementation.\n"+
				"seed %s, %s\n"+
				"raise RunOptions.ObservationSamples or MaxSteps; if the observation cannot happen, correct it or remove it from the spec",
				name, samples, steps, s.quint.Seed, s.versions)
			continue
		}
		found := m.loadTrace(t, "observation_"+name, files[0])
		pass = m.replay(t, s, []trace[D, S]{found})
		traces = append(traces, found)
	}
	return traces
}

// RunTest replays the trace of one `run` definition, produced by `quint test`.
// It needs Spec.ActionVar, because `quint test` does not record actions. It
// saves nothing: the definition and the seed already determine the trace. The
// seed is QUINT_SEED, else random, and it is logged. Each nondet pick of the
// definition gets the one value that the seed gives. `quint test` checks no
// invariants, so RunTest does not either.
func (m *Table[D, S]) RunTest(t *testing.T, name string) {
	t.Helper()
	s := newSession(t, m.spec, "")
	files := s.test(t, name)
	for _, file := range files {
		if endsWithoutState(t, file) {
			t.Fatalf("%s: the last step of this run has no state in the trace, so there is nothing to compare\n"+
				"RunTest does not support a run that ends in .fail(), because quint records neither the refused action nor a state for it; "+
				"end the run before that step, or give the spec an action for the refusal", name)
		}
	}
	m.replay(t, s, m.load(t, files))
	s.requireReplay(t)
}

// trace is a decoded trace file.
type trace[D, S any] struct {
	name  string // of the subtest
	file  string
	steps []step[D, S]
}

// load decodes all new traces, before any driver exists.
func (m *Table[D, S]) load(t *testing.T, files []string) []trace[D, S] {
	t.Helper()
	traces := make([]trace[D, S], len(files))
	for i, file := range files {
		traces[i] = m.loadTrace(t, fmt.Sprintf("trace_%d", i), file)
	}
	return traces
}

func (m *Table[D, S]) loadTrace(t *testing.T, name, file string) trace[D, S] {
	t.Helper()
	steps, err := m.read(file)
	if v, ok := errors.AsType[missingVariable](err); ok {
		t.Fatalf("%s: %v, so there is nothing to compare\n"+
			"the spec does not assign %s in this step; assign it in init and in every action, also where the value stays the same", name, err, string(v))
	}
	if err != nil {
		t.Fatalf("%s: %v", name, err)
	}
	return trace[D, S]{name, file, steps}
}

func (m *Table[D, S]) read(file string) ([]step[D, S], error) {
	raw, err := readTrace(file, m.spec.ActionVar)
	if err != nil {
		return nil, err
	}
	steps := make([]step[D, S], len(raw))
	for i, r := range raw {
		if steps[i], err = m.decode(r); err != nil {
			return nil, fmt.Errorf("step %d, action %q: %w", i, r.action, err)
		}
	}
	return steps, nil
}

func (m *Table[D, S]) decode(r rawStep) (step[D, S], error) {
	s := step[D, S]{action: r.action}
	h, ok := m.handlers[r.action]
	if !ok {
		return s, errors.New("the table has no handler for this action: gonnect-gen did not find it in the spec, or no On call names it")
	}
	var err error
	if s.call, err = h(r.picks); err != nil {
		return s, err
	}
	for _, name := range m.spec.Skipped {
		delete(r.state, name)
	}
	state := reflect.ValueOf(&s.state).Elem()
	for i := range state.NumField() {
		f := state.Type().Field(i)
		if !f.IsExported() {
			continue // record refuses it
		}
		name, _ := fieldTag(f)
		if _, ok := r.state[name]; !ok {
			if err := untagged(state.Type(), f); err != nil {
				return s, fmt.Errorf("spec state: %w", err)
			}
			return s, fmt.Errorf("spec state: %w", missingVariable(name))
		}
	}
	if err := m.dec.record(r.state, state); err != nil {
		return s, fmt.Errorf("spec state: %w", err)
	}
	return s, nil
}

func (m *Table[D, S]) unexercised(traces []trace[D, S]) []string {
	reached := map[string]bool{}
	for _, trace := range traces {
		for _, s := range trace.steps {
			reached[s.action] = true
		}
	}
	return slices.DeleteFunc(slices.Clone(m.actions), func(a string) bool { return reached[a] })
}
