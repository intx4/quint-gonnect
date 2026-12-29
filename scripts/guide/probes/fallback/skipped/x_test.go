package x_test

import (
	"context"
	"errors"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/bank"
	"github.com/intx4/quint-gonnect/replay"
)

type state struct {
	Balance int `itf:"balance"`
}

type amount struct {
	Amount int `itf:"amount"`
}

type driver struct{ account bank.Account }

func (d *driver) State(context.Context) (state, error) {
	return state{Balance: d.account.Balance()}, nil
}

func TestBank(t *testing.T) {
	spec := replay.SpecFile("../bank/bank.qnt")
	spec.Skipped = []string{"ledger"}
	table := replay.NewTable[*driver, state](spec, func(*testing.T) *driver { return &driver{} })
	table.On("init", func(*driver, context.Context, struct{}) error { return nil })
	table.On("deposit", func(d *driver, _ context.Context, p amount) error {
		d.account.Deposit(p.Amount)
		return nil
	})
	table.On("withdraw", func(d *driver, _ context.Context, p amount) error {
		return d.account.Withdraw(p.Amount)
	})
	table.On("withdrawRefused", func(d *driver, _ context.Context, p amount) error {
		if err := d.account.Withdraw(p.Amount); !errors.Is(err, bank.ErrInsufficientFunds) {
			return errors.New("the withdrawal was not refused")
		}
		return nil
	})
	table.Run(t, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
