package params_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/testdata/params/paramsmbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec params.qnt

func TestParams(t *testing.T) {
	names := map[paramsmbttest.Name]bool{}
	paramsmbttest.Run(t, func(*testing.T) paramsmbttest.Driver { return &driver{names: names} }, gonnect.RunOptions{})
	if len(names) != 4 {
		t.Errorf("want calls from all three call sites, got the names %v", names)
	}
}

type driver struct {
	n     int
	who   paramsmbttest.Name
	names map[paramsmbttest.Name]bool
}

func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Add(_ context.Context, name paramsmbttest.Name, amount int) error {
	d.n += amount
	d.who = name
	d.names[name] = true
	return nil
}

func (d *driver) State(context.Context) (paramsmbttest.State, error) {
	return paramsmbttest.State{N: d.n, Who: d.who}, nil
}
