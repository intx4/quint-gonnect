package x_test

import (
	"context"
	"errors"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	mbt "guide/probes/gaps/environment/specmbttest"
)

type driver struct{ n int }

func newDriver(*testing.T) mbt.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	mbt.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1"})
}
func (d *driver) Init(context.Context) error               { d.n = 0; return nil }
func (d *driver) State(context.Context) (mbt.State, error) { return mbt.State{N: d.n}, nil }
func (d *driver) Increment(context.Context) error {
	return errors.New("dial tcp 127.0.0.1:27017: connection refused")
}
