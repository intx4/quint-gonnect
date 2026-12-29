package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/11-quint-test/counter/countermbttest"
)

type driver struct{ n int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error { return nil }

func TestAddThenReset(t *testing.T)                        { mbt.RunTest(t, newDriver, "addThenResetTest") }
func (d *driver) Reset(context.Context) error              { d.n = 0; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{Count: d.n}, nil }
func (d *driver) Add(_ context.Context, by int) error      { d.n += by; return nil }
