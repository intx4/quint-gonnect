// Package bankbyhand_test replays the spec of examples/bank without generated
// code. This is the fallback for a spec that gonnect-gen rejects: the test names
// the actions and the picks itself, and nothing checks them against the spec
// before a trace reaches them.
package bankbyhand_test

import (
	"context"
	"errors"
	"fmt"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/bank"
	"github.com/intx4/quint-gonnect/replay"
)

// state has a field for each state variable of the spec, named by its tag.
type state struct {
	Balance int   `itf:"balance"`
	Ledger  []int `itf:"ledger"`
}

type driver struct{ account bank.Account }

func (d *driver) State(context.Context) (state, error) {
	return state{Balance: d.account.Balance(), Ledger: d.account.Ledger()}, nil
}

// amount has a field for each nondet pick of a step, named by its tag.
type amount struct {
	Amount int `itf:"amount"`
}

func TestBank(t *testing.T) {
	table := replay.NewTable[*driver, state](
		replay.SpecFile("../bank/bank.qnt"),
		func(*testing.T) *driver { return &driver{} },
	)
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
			return fmt.Errorf("want %q, got %v", bank.ErrInsufficientFunds, err)
		}
		return nil
	})
	table.Run(t, gonnect.RunOptions{})
}
