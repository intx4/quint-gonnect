package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/07-state/clock/leasesmbttest"
)

type driver struct {
	now       int
	expiresAt map[mbt.Key]int
}

func TestSpec(t *testing.T) {
	mbt.Run(t, func(*testing.T) mbt.Driver { return &driver{expiresAt: map[mbt.Key]int{}} }, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error                 { return nil }
func (d *driver) Acquire(_ context.Context, k mbt.Key) error { d.expiresAt[k] = d.now + 2; return nil }
func (d *driver) Tick(context.Context) error                 { d.now++; return nil }
func (d *driver) State(context.Context) (mbt.State, error) {
	return mbt.State{Now: d.now, ExpiresAt: d.expiresAt}, nil
}
