package branches_test

import (
	"context"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/branches/branchesmbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec branches.qnt

// account and bank are the implementation under test.
type account struct {
	limit, balance int
	lastOwner      string
	excess         int // of the last deposit, if it was refused
}

func (a *account) deposit(owner string, amount int) {
	if excess := a.balance + amount - a.limit; excess > 0 {
		a.lastOwner, a.excess = "", excess
		return
	}
	a.balance += amount
	a.lastOwner, a.excess = owner, 0
}

type bank struct {
	north, south account
	journal      []branchesmbttest.Entry
}

func (b *bank) transfer(amount int) {
	b.north.balance -= amount
	b.south.balance += amount
	b.journal = append(b.journal, branchesmbttest.EntryTransfer)
}

type driver struct{ bank bank }

func (d *driver) Init(context.Context) error {
	d.bank = bank{north: account{limit: 10}, south: account{limit: 20}}
	return nil
}

func (d *driver) NorthDeposit(_ context.Context, owner branchesmbttest.Owner, amount branchesmbttest.Cents) error {
	d.bank.north.deposit(string(owner), int(amount))
	d.bank.journal = append(d.bank.journal, branchesmbttest.EntryDeposit)
	return nil
}

func (d *driver) SouthDeposit(_ context.Context, owner branchesmbttest.Owner, amount branchesmbttest.Cents) error {
	d.bank.south.deposit(string(owner), int(amount))
	d.bank.journal = append(d.bank.journal, branchesmbttest.EntryDeposit)
	return nil
}

func (d *driver) Transfer(_ context.Context, moved int) error {
	d.bank.transfer(moved)
	return nil
}

func (d *driver) AuditBranches(context.Context) error {
	d.bank.journal = append(d.bank.journal, branchesmbttest.EntryAudit)
	return nil
}

func outcome(a account) branchesmbttest.Outcome {
	switch {
	case a.excess > 0:
		return branchesmbttest.OutcomeRejected{Excess: branchesmbttest.Cents(a.excess)}
	case a.lastOwner != "":
		return branchesmbttest.OutcomeAccepted{Value: branchesmbttest.Owner(a.lastOwner)}
	}
	return branchesmbttest.OutcomeOpened{}
}

func (d *driver) State(context.Context) (branchesmbttest.State, error) {
	return branchesmbttest.State{
		NorthBalance: branchesmbttest.Cents(d.bank.north.balance),
		NorthOutcome: outcome(d.bank.north),
		SouthBalance: branchesmbttest.Cents(d.bank.south.balance),
		SouthOutcome: outcome(d.bank.south),
		Entries:      append([]branchesmbttest.Entry{}, d.bank.journal...),
	}, nil
}

func TestBranches(t *testing.T) {
	branchesmbttest.Run(t, func(*testing.T) branchesmbttest.Driver { return &driver{} }, gonnect.RunOptions{})
}
