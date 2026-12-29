module account {
  import money.* from "./money"

  const LIMIT: int

  type Owner = str
  type Outcome = Opened | Accepted(Owner) | Rejected({ excess: Cents })

  var balance: Cents
  var outcome: Outcome

  action open = all { balance' = 0, outcome' = Opened }
  action keep = all { balance' = balance, outcome' = outcome }

  action deposit(owner: Owner, amount: Cents): bool =
    if (balance + amount > LIMIT) all {
      balance' = balance,
      outcome' = Rejected({ excess: balance + amount - LIMIT }),
    } else all {
      balance' = balance + amount,
      outcome' = Accepted(owner),
    }

  action withdraw(amount: Cents): bool = all { balance >= amount, balance' = balance - amount, outcome' = outcome }
  action receive(amount: Cents): bool = all { balance + amount <= LIMIT, balance' = balance + amount, outcome' = outcome }
}
