// Package x_test makes the mistakes that show only when a trace reaches them.
package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/replay"
)

type state struct {
	Balance int   `itf:"balance"`
	Ledger  []int `itf:"ledger"`
}

type driver struct{}

func (driver) State(context.Context) (state, error) { return state{}, nil }

func newDriver(*testing.T) driver { return driver{} }

func start(driver, context.Context, struct{}) error { return nil }

// With this seed, the first trace starts with a deposit.
var options = gonnect.RunOptions{Seed: "0x4", NoSavedTraces: true}

func TestNoHandler(t *testing.T) {
	table := replay.NewTable[driver, state](replay.SpecFile("../bank/bank.qnt"), newDriver)
	table.On("init", start)
	table.Run(t, options)
}

func TestWrongPick(t *testing.T) {
	type amount struct {
		Amount int `itf:"amout"`
	}
	table := replay.NewTable[driver, state](replay.SpecFile("../bank/bank.qnt"), newDriver)
	table.On("init", start)
	table.On("deposit", func(driver, context.Context, amount) error { return nil })
	table.Run(t, options)
}

type balanceOnly struct {
	Balance int `itf:"balance"`
}

type balanceDriver struct{}

func (balanceDriver) State(context.Context) (balanceOnly, error) { return balanceOnly{}, nil }

func TestMissingField(t *testing.T) {
	table := replay.NewTable[balanceDriver, balanceOnly](
		replay.SpecFile("../bank/bank.qnt"),
		func(*testing.T) balanceDriver { return balanceDriver{} },
	)
	table.On("init", func(balanceDriver, context.Context, struct{}) error { return nil })
	table.Run(t, options)
}

type untagged struct {
	Balance int
	Ledger  []int `itf:"ledger"`
}

type untaggedDriver struct{}

func (untaggedDriver) State(context.Context) (untagged, error) { return untagged{}, nil }

func TestFieldWithoutTag(t *testing.T) {
	table := replay.NewTable[untaggedDriver, untagged](
		replay.SpecFile("../bank/bank.qnt"),
		func(*testing.T) untaggedDriver { return untaggedDriver{} },
	)
	table.On("init", func(untaggedDriver, context.Context, struct{}) error { return nil })
	table.Run(t, options)
}
