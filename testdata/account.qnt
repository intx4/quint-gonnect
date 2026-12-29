/// A bank account that refuses to be overdrawn.
module account {
  import money.* from "./money"

  var balance: int
  var outcome: Outcome

  action init = all { balance' = 0, outcome' = Opened }

  action deposit = {
    nondet amount = 1.to(10).oneOf()
    all { balance' = balance + amount, outcome' = Accepted }
  }

  action withdraw = {
    nondet amount = 1.to(10).oneOf()
    if (amount > balance) all {
      balance' = balance,
      outcome' = Rejected({ missing: amount - balance }),
    } else all {
      balance' = balance - amount,
      outcome' = Accepted,
    }
  }

  action step = any {
    deposit,
    all { balance > 0, withdraw },
  }
}
