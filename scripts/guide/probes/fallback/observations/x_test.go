package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/replay"
)

type state struct {
	Balance int `itf:"balance"`
}

type win struct {
	Win int `itf:"win"`
}

type driver struct{ balance int }

func (d *driver) State(context.Context) (state, error) { return state{d.balance}, nil }

func replaySlots(t *testing.T, spec replay.Spec) {
	table := replay.NewTable[*driver, state](spec, func(*testing.T) *driver { return &driver{} })
	table.On("init", func(*driver, context.Context, struct{}) error { return nil })
	table.On("play", func(d *driver, _ context.Context, p win) error { d.balance += p.Win; return nil })
	table.Run(t, gonnect.RunOptions{Seed: "0x1", NoSavedTraces: true})
}

func TestUnnamed(t *testing.T) { replaySlots(t, replay.SpecFile("slots.qnt")) }

func TestNamed(t *testing.T) {
	spec := replay.SpecFile("slots.qnt")
	spec.Observations = []string{"jackpot"}
	replaySlots(t, spec)
}
