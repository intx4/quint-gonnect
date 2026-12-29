package transfer_test

import (
	"context"
	"maps"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/testdata/transfer/transfermbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec transfer.qnt

func TestTransfer(t *testing.T) {
	transfermbttest.Run(t, func(*testing.T) transfermbttest.Driver { return &driver{bank{"ann": 5, "bob": 5}} }, gonnect.RunOptions{})
}

type bank map[string]int

func (b bank) send(payer, payee string) {
	b[payer]--
	b[payee]++
}

type driver struct{ bank bank }

func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Send(_ context.Context, picks transfermbttest.SendPicks) error {
	d.bank.send(picks.Payer, picks.Payee)
	return nil
}

func (d *driver) State(context.Context) (transfermbttest.State, error) {
	return transfermbttest.State{Balances: maps.Clone(d.bank)}, nil
}
