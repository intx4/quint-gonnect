package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/13-observations/earlier-failure/countermbttest"
)

type driver struct{ n int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}

func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Increment(context.Context) error { d.n += 2; return nil } // a bug

func (d *driver) State(context.Context) (mbt.State, error) {
	return mbt.State{N: d.n}, nil
}
