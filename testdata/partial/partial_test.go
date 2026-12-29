package partial_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/testdata/partial/partialmbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec partial.qnt

func TestPartial(t *testing.T) {
	partialmbttest.Run(t, func(*testing.T) partialmbttest.Driver { return &driver{} }, gonnect.RunOptions{})
}

type driver struct{ now partialmbttest.State }

func (d *driver) Init(context.Context) error { return nil }
func (d *driver) Add(context.Context) error  { d.now.Total++; return nil }
func (d *driver) Sub(context.Context) error  { d.now.Total--; return nil }

func (d *driver) State(context.Context) (partialmbttest.State, error) { return d.now, nil }
