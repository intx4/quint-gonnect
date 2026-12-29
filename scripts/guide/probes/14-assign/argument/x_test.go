package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/14-assign/argument/ledgermbttest"
)

type driver struct {
	n    int
	last mbt.Last
}

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x3", NoSavedTraces: true})
}

func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Add(context.Context) error { d.n++; d.last = "Add"; return nil }
func (d *driver) Sub(context.Context) error { d.n--; d.last = "Sub"; return nil }

func (d *driver) State(context.Context) (mbt.State, error) {
	return mbt.State{Total: d.n, Last: d.last}, nil
}
