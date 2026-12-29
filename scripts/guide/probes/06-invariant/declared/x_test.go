package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/06-invariant/declared/ledgermbttest"
)

type driver struct{ total int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Add(_ context.Context, amount int) error  { d.total += amount; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{Total: d.total}, nil }
