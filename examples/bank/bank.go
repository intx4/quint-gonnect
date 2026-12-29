// Package bank is an account in memory that keeps a ledger of its movements.
package bank

import (
	"errors"
	"slices"
)

var ErrInsufficientFunds = errors.New("insufficient funds")

type Account struct {
	balance int
	ledger  []int
}

func (a *Account) Balance() int { return a.balance }

// Ledger returns one entry for each movement, negative for a withdrawal.
func (a *Account) Ledger() []int { return slices.Clone(a.ledger) }

func (a *Account) Deposit(amount int) {
	a.balance += amount
	a.ledger = append(a.ledger, amount)
}

// Withdraw returns ErrInsufficientFunds, and changes nothing, if the balance is
// less than amount.
func (a *Account) Withdraw(amount int) error {
	if amount > a.balance {
		return ErrInsufficientFunds
	}
	a.balance -= amount
	a.ledger = append(a.ledger, -amount)
	return nil
}
