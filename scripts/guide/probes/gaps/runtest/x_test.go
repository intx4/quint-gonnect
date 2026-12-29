package x_test

import (
	"context"
	"testing"

	mbt "guide/probes/gaps/runtest/countermbttest"
)

type driver struct{ n int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.RunTest(t, newDriver, "resetTest")
}

// TestUnchecked passes, although the run breaks the invariant.
func TestUnchecked(t *testing.T) { mbt.RunTest(t, newAdder, "uncheckedTest") }

func TestChecked(t *testing.T) { mbt.RunTest(t, newAdder, "checkedTest") }

func TestAny(t *testing.T) { mbt.RunTest(t, newAdder, "anyTest") }

type adder struct{ driver }

func newAdder(*testing.T) mbt.Driver { return &adder{} }

func (d *adder) Add(_ context.Context, by int) error { d.n += by; return nil }

func (d *driver) Init(context.Context) error               { d.n = 0; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{Count: d.n}, nil }
func (d *driver) Add(context.Context, int) error           { panic("never called") }
func (d *driver) Reset(context.Context) error              { d.n = 0; return nil }
