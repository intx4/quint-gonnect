package x_test

import (
	"context"
	"fmt"
	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/07-state/handle/locksmbttest"
	"testing"
)

type owner struct {
	proc mbt.Proc
	key  mbt.Key
}
type lease struct{ owner owner }
type driver struct{ leases map[owner]*lease }

func newDriver(*testing.T) mbt.Driver { return &driver{leases: map[owner]*lease{}} }
func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error { return nil }
func (d *driver) Acquire(_ context.Context, p mbt.Proc, k mbt.Key) error {
	d.leases[owner{p, k}] = &lease{owner{p, k}}
	return nil
}
func (d *driver) release(p mbt.Proc, k mbt.Key) error {
	if _, ok := d.leases[owner{p, k}]; !ok {
		return fmt.Errorf("%s holds no lease on %s", p, k)
	}
	delete(d.leases, owner{p, k})
	return nil
}

func (d *driver) Release(_ context.Context, h mbt.Handle) error { return d.release(h.Proc, h.Key) }
func (d *driver) State(context.Context) (mbt.State, error) {
	var s mbt.State
	for o := range d.leases {
		s.Handles = append(s.Handles, mbt.Handle{Proc: o.proc, Key: o.key})
	}
	return s, nil
}
