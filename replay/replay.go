package replay

import (
	"context"
	"fmt"
	"reflect"
	"runtime/debug"
	"strings"
	"testing"
)

// replaySaved replays the traces that failed in earlier runs. It runs all of
// them and reports whether they pass.
func (m *Table[D, S]) replaySaved(t *testing.T, s *session) bool {
	t.Helper()
	pass := true
	for _, file := range savedTraces(t, s.corpus) {
		pass = s.subtest(t, "saved_"+traceName(file), func(t *testing.T) {
			steps, err := m.read(file)
			if err != nil {
				t.Fatalf("the saved trace %s no longer fits the Go types: %v\n"+
					"the spec changed since the trace was saved; delete the file", file, err)
			}
			m.replayTrace(t, s, steps, "replayed from "+file+
				"\nif the behaviour of the spec changed on purpose since it was saved, delete the file")
		}) && pass
	}
	return pass
}

// replay stops at the first trace that fails, saves it, and returns false.
func (m *Table[D, S]) replay(t *testing.T, s *session, traces []trace[D, S]) bool {
	for _, trace := range traces {
		if !s.subtest(t, trace.name, func(t *testing.T) {
			// Registered first, so that it also sees failures of the driver's cleanup.
			t.Cleanup(func() {
				if t.Failed() && s.corpus != "" {
					s.save(t, trace.name, trace.file)
				}
			})
			m.replayTrace(t, s, trace.steps, s.reproduce)
		}) {
			return false
		}
	}
	return true
}

func (m *Table[D, S]) replayTrace(t *testing.T, s *session, steps []step[D, S], origin string) {
	origin += "\n" + s.versions
	at, done := -1, false
	defer func() {
		if done || !s.replaying {
			return
		}
		// The driver called t.FailNow or t.SkipNow. A skipped trace would look
		// like a pass.
		if at < 0 {
			t.Errorf("newDriver ended the test before any step was replayed\n%s", origin)
			return
		}
		t.Errorf("step %d, %s: the driver ended the test\n%s\n%s", at, steps[at].action, history(steps[:at+1]), origin)
	}()

	var d D
	err := guard("newDriver", func() error { d = m.newDriver(t); s.stopIfPaused(t); return nil })
	if err != nil {
		done = true
		t.Fatalf("%v\n%s", err, origin)
	}
	for i, step := range steps {
		at = i
		s.steps++
		if err := replayStep(t.Context(), t, s, d, step); err != nil {
			done = true
			t.Fatalf("step %d, %s: %v\n%s\n%s%s", i, step.action, err, history(steps[:i+1]), origin, stackOf(err))
		}
	}
	done = true
}

func replayStep[D BaseDriver[S], S any](ctx context.Context, t *testing.T, s *session, d D, step step[D, S]) error {
	err := guard("driver method", func() error { return step.call.run(ctx, d) })
	s.stopIfPaused(t)
	if err != nil {
		return err
	}
	var got S
	err = guard("State", func() (err error) { got, err = d.State(ctx); return err })
	s.stopIfPaused(t)
	if err != nil {
		return err
	}
	if lines := diff("", reflect.ValueOf(step.state), reflect.ValueOf(got)); len(lines) > 0 {
		return fmt.Errorf("states diverge\n%s", strings.Join(lines, "\n"))
	}
	return nil
}

type panicError struct {
	what  string
	value any
	stack []byte
}

func (e *panicError) Error() string { return fmt.Sprintf("%s panicked: %v", e.what, e.value) }

// guard calls driver code, which may fail or panic.
func guard(what string, f func() error) (err error) {
	defer func() {
		if v := recover(); v != nil {
			err = &panicError{what, v, debug.Stack()}
		}
	}()
	if err := f(); err != nil {
		return fmt.Errorf("%s failed: %w", what, err)
	}
	return nil
}

func stackOf(err error) string {
	if p, ok := err.(*panicError); ok {
		return "\n\n" + string(p.stack)
	}
	return ""
}

func history[D, S any](steps []step[D, S]) string {
	var b strings.Builder
	b.WriteString("after these steps:")
	for i, s := range steps {
		fmt.Fprintf(&b, "\n  %d. %s", i, s.call.text)
	}
	return b.String()
}
