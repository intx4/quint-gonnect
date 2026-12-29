// Package x_test shows a difference that the comparison does not see: the test
// passes, although the implementation has a key twice.
package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/replay"
)

type state struct {
	Seats map[*int]string `itf:"seats"`
}

type driver struct{}

func (driver) State(context.Context) (state, error) {
	return state{map[*int]string{new(1): "ann", new(1): "ann"}}, nil
}

func TestSpec(t *testing.T) {
	table := replay.NewTable[driver, state](
		replay.SpecFile("seats.qnt"),
		func(*testing.T) driver { return driver{} },
	)
	for _, action := range []string{"init", "keep"} {
		table.On(action, func(driver, context.Context, struct{}) error { return nil })
	}
	table.Run(t, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}
