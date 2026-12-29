// Package x_test decodes a state into Go types that do not fit it.
package x_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/replay"
)

type shape interface{ isShape() }

type dot struct{}

type circle struct {
	Value int `itf:"value,payload"`
}

type cloud struct {
	Value gonnect.Set[int] `itf:"value,payload"`
}

func (dot) isShape()    {}
func (circle) isShape() {}
func (cloud) isShape()  {}

type driver[S any] struct{ state S }

func (d driver[S]) State(context.Context) (S, error) { return d.state, nil }

// replayWith checks one variable, the one that S has a field for.
func replayWith[S any](t *testing.T, want S, skipped ...string) {
	spec := replay.SpecFile("shapes.qnt")
	spec.Skipped = skipped
	spec.Sums = []replay.Sum{
		replay.SumOf(map[string]shape{"Dot": dot{}, "Circle": circle{}, "Cloud": cloud{}}),
	}
	table := replay.NewTable[driver[S], S](spec, func(*testing.T) driver[S] { return driver[S]{want} })
	for _, action := range []string{"init", "keep"} {
		table.On(action, func(driver[S], context.Context, struct{}) error { return nil })
	}
	table.Run(t, gonnect.RunOptions{Seed: "0x1", Traces: 1, NoSavedTraces: true})
}

func TestVariantInString(t *testing.T) {
	type state struct {
		Shape string `itf:"shape"`
	}
	replayWith(t, state{}, "queue", "procs", "sizes")
}

func TestVariantInPointer(t *testing.T) {
	type state struct {
		Shape *int `itf:"shape"`
	}
	replayWith(t, state{}, "queue", "procs", "sizes")
}

func TestVariantInInterface(t *testing.T) {
	type state struct {
		Shape shape `itf:"shape"`
	}
	replayWith(t, state{circle{5}}, "queue", "procs", "sizes")
}

func TestListInSet(t *testing.T) {
	type state struct {
		Queue gonnect.Set[int] `itf:"queue"`
	}
	replayWith(t, state{}, "shape", "procs", "sizes")
}

func TestSetInSlice(t *testing.T) {
	type state struct {
		Procs []int `itf:"procs"`
	}
	replayWith(t, state{}, "shape", "queue", "sizes")
}

type Procs gonnect.Set[int]

func TestSetInDefinedType(t *testing.T) {
	type state struct {
		Procs Procs `itf:"procs"`
	}
	replayWith(t, state{}, "shape", "queue", "sizes")
}

func TestMapKey(t *testing.T) {
	type state struct {
		Sizes map[shape]int `itf:"sizes"`
	}
	replayWith(t, state{}, "shape", "queue", "procs")
}

func TestUnexportedField(t *testing.T) {
	type state struct {
		queue []int `itf:"queue"`
	}
	replayWith(t, state{}, "shape", "procs", "sizes")
}
