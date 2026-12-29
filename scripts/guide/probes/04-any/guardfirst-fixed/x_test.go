package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/04-any/guardfirst-fixed/countermbttest"
)

type driver struct{ n, log int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Increment(context.Context) error          { d.n++; d.log++; return nil }
func (d *driver) Reset(context.Context) error              { d.n = 0; d.log++; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{N: d.n, Log: d.log}, nil }
