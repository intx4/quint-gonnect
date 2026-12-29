package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/13-observations/not-reached/countermbttest"
)

type driver struct {
	n       int
	wrapped bool
}

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}

func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Increment(context.Context) error {
	d.wrapped = d.n == 1000
	d.n++
	if d.wrapped {
		d.n = 0
	}
	return nil
}

func (d *driver) State(context.Context) (mbt.State, error) {
	return mbt.State{N: d.n, Wrapped: d.wrapped}, nil
}
