module bank {
  type Account = str
  pure val ACCOUNTS = Set("ann", "bob")
  var balance: Account -> int

  action init = balance' = ACCOUNTS.mapBy(_ => 0)

  action deposit(account: Account, amount: int): bool =
    balance' = balance.setBy(account, b => b + amount)

  action step = any {
    {
      nondet account = ACCOUNTS.oneOf()
      nondet amount = Set(10).oneOf()
      deposit(account, amount)
    },
    {
      nondet account = ACCOUNTS.oneOf()
      nondet amount = Set(balance.get(account) + 1).oneOf()
      deposit(account, amount)
    },
  }
}
