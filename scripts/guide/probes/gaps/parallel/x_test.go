package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/gaps/parallel/countermbttest"
)

type driver struct{ n int }

func newDriver(t *testing.T) mbt.Driver {
	t.Parallel()
	return &driver{}
}

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error               { d.n = 0; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{N: d.n}, nil }
func (d *driver) Increment(context.Context) error          { d.n++; return nil }
