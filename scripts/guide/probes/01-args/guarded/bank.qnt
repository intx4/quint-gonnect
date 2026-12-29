module bank {
  var balance: str -> int
  var open: bool
  pure val ACCOUNTS = Set("ann", "bob")
  action init = all { balance' = Map("ann" -> 9, "bob" -> 9), open' = true }
  action transfer(payer: str, payee: str): bool = all {
    balance' = balance.setBy(payer, b => b - 1).setBy(payee, b => b + 1),
    open' = not(open),
  }
  action step = any {
    all { open, { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(a, b) } },
    all { not(open), { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(b, a) } },
  }
}
