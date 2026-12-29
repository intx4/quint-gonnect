module bank {
  type Account = str
  pure val ACCOUNTS = Set("ann", "bob")
  var balance: Account -> int

  action init = balance' = ACCOUNTS.mapBy(_ => 9)

  action transfer(payer: Account, payee: Account): bool =
    balance' = balance.setBy(payer, b => b - 1).setBy(payee, b => b + 1)

  action step = any {
    { nondet a = ACCOUNTS.oneOf() nondet b = ACCOUNTS.oneOf() transfer(a, b) },
    { nondet c = ACCOUNTS.oneOf() nondet d = ACCOUNTS.oneOf() transfer(d, c) },
  }
}
