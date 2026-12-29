package x_test

import (
	"context"
	"testing"

	"github.com/intx4/quint-gonnect/replay"
)

type state struct {
	N int `itf:"n"`
}

type driver struct{}

func (driver) State(context.Context) (state, error) { return state{}, nil }

func start(driver, context.Context, struct{}) error { return nil }

func TestTwice(*testing.T) {
	table := replay.NewTable[driver, state](
		replay.SpecFile("../bank/bank.qnt"),
		func(*testing.T) driver { return driver{} },
	)
	table.On("init", start)
	table.On("init", start)
}
