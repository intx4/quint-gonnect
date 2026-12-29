/// A bank account that refuses to go below zero. A refused withdrawal is an
/// action of its own, so the spec needs no variable for the last result.
module bank {
  var balance: int
  /// One entry for each movement, negative for a withdrawal.
  var ledger: List[int]

  action init = all { balance' = 0, ledger' = [] }

  action deposit(amount: int): bool = all {
    balance' = balance + amount,
    ledger' = ledger.append(amount),
  }

  action withdraw(amount: int): bool = all {
    amount <= balance,
    balance' = balance - amount,
    ledger' = ledger.append(-amount),
  }

  action withdrawRefused(amount: int): bool = all {
    amount > balance,
    balance' = balance,
    ledger' = ledger,
  }

  action step = {
    nondet amount = 1.to(3).oneOf()
    any { deposit(amount), withdraw(amount), withdrawRefused(amount) }
  }

  invariant neverNegative = balance >= 0
}
