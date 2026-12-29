package ledger_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/testdata/ledger/ledgermbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec ledger.qnt

func TestLedger(t *testing.T) {
	ledgermbttest.Run(t, func(*testing.T) ledgermbttest.Driver { return &driver{} }, gonnect.RunOptions{})
}

type driver struct{ total int }

func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Add(_ context.Context, amount int) error {
	d.total += amount
	return nil
}

func (d *driver) State(context.Context) (ledgermbttest.State, error) {
	return ledgermbttest.State{Total: d.total}, nil
}
