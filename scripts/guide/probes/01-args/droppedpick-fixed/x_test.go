package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/01-args/droppedpick-fixed/bankmbttest"
)

type driver struct{ b, f int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Deposit(_ context.Context, amount int, fee int) error {
	d.b += amount
	d.f += fee
	return nil
}
func (d *driver) State(context.Context) (mbt.State, error) {
	return mbt.State{Balance: d.b, Fees: d.f}, nil
}
