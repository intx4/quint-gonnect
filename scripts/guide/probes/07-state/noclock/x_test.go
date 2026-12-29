package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/07-state/noclock/leasesmbttest"
)

type driver struct{ live gonnect.Set[mbt.Key] }

func TestSpec(t *testing.T) {
	mbt.Run(t, func(*testing.T) mbt.Driver { return &driver{} }, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error                 { return nil }
func (d *driver) Acquire(_ context.Context, k mbt.Key) error { d.live = append(d.live, k); return nil }

// Expire has nothing to call: the implementation expires leases by its clock.
func (d *driver) Expire(context.Context, mbt.Key) error    { return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{Live: d.live}, nil }
