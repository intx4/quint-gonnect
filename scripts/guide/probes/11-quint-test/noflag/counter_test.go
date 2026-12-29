package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"guide/probes/11-quint-test/noflag/countermbttest"
)

type driver struct{ n int }

func newDriver(*testing.T) countermbttest.Driver { return &driver{} }

func TestSpec(t *testing.T) {
	countermbttest.Run(t, newDriver, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
func (d *driver) Init(context.Context) error { return nil }

func TestAddThenReset(t *testing.T)           { countermbttest.RunTest(t, newDriver, "addThenResetTest") }
func (d *driver) Reset(context.Context) error { d.n = 0; return nil }
func (d *driver) State(context.Context) (countermbttest.State, error) {
	return countermbttest.State{Count: d.n, LastAction: nil}, nil
}
func (d *driver) Add(_ context.Context, by int) error { d.n += by; return nil }
