package turnstile_test

import (
	"context"
	"fmt"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/turnstile/turnstilembttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec turnstile.qnt -skip inside

// turnstile is the implementation under test. It does not know who is inside.
type turnstile struct{ unlocked bool }

func (s *turnstile) insertCoin() { s.unlocked = true }

func (s *turnstile) pass(vip bool) bool {
	ok := s.unlocked || vip
	s.unlocked = false
	return ok
}

type driver struct{ turnstile turnstile }

func (d *driver) Init(context.Context) error       { return nil }
func (d *driver) InsertCoin(context.Context) error { d.turnstile.insertCoin(); return nil }

func (d *driver) Enter(_ context.Context, v turnstilembttest.Visitor) error {
	if !d.turnstile.pass(v.Vip) {
		return fmt.Errorf("%s was refused", v.Name)
	}
	return nil
}

func (d *driver) State(context.Context) (turnstilembttest.State, error) {
	return turnstilembttest.State{Locked: !d.turnstile.unlocked}, nil
}

func TestTurnstile(t *testing.T) {
	turnstilembttest.Run(t, func(*testing.T) turnstilembttest.Driver { return &driver{} }, gonnect.RunOptions{})
}
