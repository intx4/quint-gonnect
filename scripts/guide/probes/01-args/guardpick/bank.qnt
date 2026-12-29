module bank {
  var balance: int
  action init = balance' = 0
  action deposit(amount: int): bool = balance' = balance + amount
  action step = any {
    {
      nondet amount = 1.to(9).oneOf()
      nondet online = Set(true, false).oneOf()
      all { online, deposit(amount) }
    },
  }
}
