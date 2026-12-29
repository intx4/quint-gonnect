// Package twospecs_test checks two specs from one test package. Both generated
// packages have a Driver, a State and a type Product.
package twospecs_test

import (
	"context"
	"maps"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/twospecs/cartmbttest"
	"github.com/intx4/quint-gonnect/examples/twospecs/stockmbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec cart.qnt
//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec stock.qnt

func TestCart(t *testing.T) {
	cartmbttest.Run(t, func(*testing.T) cartmbttest.Driver { return &cartDriver{} }, gonnect.RunOptions{})
}

func TestStock(t *testing.T) {
	stockmbttest.Run(t, func(*testing.T) stockmbttest.Driver { return &stockDriver{} }, gonnect.RunOptions{})
}

type cartDriver struct{ items map[cartmbttest.Product]int }

func (d *cartDriver) Init(ctx context.Context) error { return d.Clear(ctx) }

func (d *cartDriver) Add(_ context.Context, product cartmbttest.Product) error {
	d.items[product]++
	return nil
}

func (d *cartDriver) Clear(context.Context) error {
	d.items = map[cartmbttest.Product]int{"pen": 0, "cup": 0}
	return nil
}

func (d *cartDriver) State(context.Context) (cartmbttest.State, error) {
	return cartmbttest.State{Items: maps.Clone(d.items)}, nil
}

type stockDriver struct{ left map[stockmbttest.Product]int }

func (d *stockDriver) Init(ctx context.Context) error { return d.Restock(ctx) }

func (d *stockDriver) Sell(_ context.Context, product stockmbttest.Product) error {
	d.left[product]--
	return nil
}

func (d *stockDriver) Restock(context.Context) error {
	d.left = map[stockmbttest.Product]int{"pen": 3, "cup": 1}
	return nil
}

func (d *stockDriver) State(context.Context) (stockmbttest.State, error) {
	return stockmbttest.State{Left: maps.Clone(d.left)}, nil
}
