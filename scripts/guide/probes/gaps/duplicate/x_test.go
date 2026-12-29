package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/gaps/duplicate/queuembttest"
)

type driver struct{ jobs []int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}

func (d *driver) Init(context.Context) error { return nil }

// Submit has a bug: it queues a job again.
func (d *driver) Submit(_ context.Context, id int) error {
	d.jobs = append(d.jobs, id)
	return nil
}
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{Jobs: d.jobs}, nil }
