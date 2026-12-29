package bank_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/bank"
	"github.com/intx4/quint-gonnect/examples/bank/bankmbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec bank.qnt

type driver struct{ account bank.Account }

func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Deposit(_ context.Context, amount int) error {
	d.account.Deposit(amount)
	return nil
}

func (d *driver) Withdraw(_ context.Context, amount int) error { return d.account.Withdraw(amount) }

func (d *driver) WithdrawRefused(_ context.Context, amount int) error {
	if err := d.account.Withdraw(amount); !errors.Is(err, bank.ErrInsufficientFunds) {
		return fmt.Errorf("want %q, got %v", bank.ErrInsufficientFunds, err)
	}
	return nil
}

func (d *driver) State(context.Context) (bankmbttest.State, error) {
	return bankmbttest.State{Balance: d.account.Balance(), Ledger: d.account.Ledger()}, nil
}

// NoSavedTraces is for mutation testing. Gremlins runs this test on mutants in this
// directory, so each killed mutant would leave its trace in bankmbttest/testdata.
var options = gonnect.RunOptions{NoSavedTraces: true}

func TestBank(t *testing.T) {
	bankmbttest.Run(t, func(*testing.T) bankmbttest.Driver { return &driver{} }, options)
}
