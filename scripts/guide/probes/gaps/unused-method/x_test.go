package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/gaps/unused-method/countermbttest"
)

type driver struct{ n int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1"})
}
func (d *driver) Init(context.Context) error               { d.n = 0; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{N: d.n}, nil }
func (d *driver) Increment(context.Context) error          { d.n++; return nil }

// Reset stays after the action reset was removed from the spec.
func (d *driver) Reset(context.Context) error { panic("never called") }
