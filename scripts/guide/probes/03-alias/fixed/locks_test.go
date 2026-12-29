package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/03-alias/fixed/locksmbttest"
)

type driver struct{ owner map[mbt.Key]mbt.Proc }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T)                                              { mbt.Run(t, newDriver, gonnect.RunOptions{}) }
func (d *driver) Init(context.Context) error                             { d.owner = map[mbt.Key]mbt.Proc{}; return nil }
func (d *driver) Acquire(_ context.Context, k mbt.Key, p mbt.Proc) error { d.owner[k] = p; return nil }
func (d *driver) State(context.Context) (mbt.State, error)               { return mbt.State{Owner: d.owner}, nil }
