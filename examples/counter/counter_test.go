package counter_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/counter"
	"github.com/intx4/quint-gonnect/examples/counter/countermbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec counter.qnt -action-var lastAction

type driver struct{ c counter.Counter }

func (d *driver) Init(context.Context) error          { return nil }
func (d *driver) Add(_ context.Context, by int) error { d.c.Add(by); return nil }
func (d *driver) Reset(context.Context) error         { d.c.Reset(); return nil }
func (d *driver) State(context.Context) (countermbttest.State, error) {
	return countermbttest.State{Count: d.c.Value()}, nil
}

func newDriver(*testing.T) countermbttest.Driver { return &driver{} }

func TestSimulation(t *testing.T) {
	countermbttest.Run(t, newDriver, gonnect.RunOptions{Traces: 20})
}

func TestAddThenReset(t *testing.T) {
	countermbttest.RunTest(t, newDriver, "addThenResetTest")
}
