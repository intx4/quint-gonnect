package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/07-state/result/locksmbttest"
)

type driver struct { // acquire is the implementation under test. It has a bug: it reports success
	// although another process holds the key.
	owner    map[mbt.Key]mbt.Proc
	acquired bool
	last     string
}

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) acquire(p mbt.Proc, k mbt.Key) bool {
	if _, held := d.owner[k]; !held {
		d.owner[k] = p
	}
	return true
}
func (d *driver) Init(context.Context) error {
	d.owner = map[mbt.Key]mbt.Proc{}
	d.last = "NoResult"
	return nil
}

func (d *driver) Acquire(_ context.Context, p mbt.Proc, k mbt.Key) error {
	if d.acquire(p, k) {
		d.last = "Acquired"
	} else {
		d.last = "Busy"
	}
	return nil
}
func (d *driver) State(context.Context) (mbt.State, error) {
	return mbt.State{Owner: d.owner, LastResult: mbt.Result(d.last)}, nil
}
