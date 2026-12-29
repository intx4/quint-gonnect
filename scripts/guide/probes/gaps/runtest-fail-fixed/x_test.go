package x_test

import (
	"context"
	"testing"

	mbt "guide/probes/gaps/runtest-fail-fixed/countermbttest"
)

type driver struct{ n int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) { mbt.RunTest(t, newDriver, "refusedTest") }

func (d *driver) Init(context.Context) error               { d.n = 0; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{Count: d.n}, nil }
func (d *driver) Add(_ context.Context, by int) error      { d.n += by; return nil }
func (d *driver) AddRefused(context.Context, int) error    { return nil }
