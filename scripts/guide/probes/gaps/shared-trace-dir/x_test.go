package x_test

import (
	"context"
	door "guide/probes/gaps/shared-trace-dir/doormbttest"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/gaps/shared-trace-dir/countermbttest"
)

type driver struct{ n int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", TraceDir: "traces"})
	door.Run(t, newDoor, gonnect.RunOptions{Seed: "0x1", TraceDir: "traces"})
}

func newDoor(*testing.T) door.Driver { return &doorDriver{} }

func (d *driver) Init(context.Context) error               { d.n = 0; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{N: d.n}, nil }
func (d *driver) Increment(context.Context) error          { d.n += 2; return nil } // a bug

type doorDriver struct{ open bool }

func (d *doorDriver) Init(context.Context) error                { return nil }
func (d *doorDriver) Toggle(context.Context) error              { d.open = !d.open; return nil }
func (d *doorDriver) State(context.Context) (door.State, error) { return door.State{Open: d.open}, nil }
