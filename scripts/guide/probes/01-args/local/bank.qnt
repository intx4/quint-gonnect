module bank {
  var balance: int
  action init = balance' = 0
  action step = any {
    {
      nondet amount = 1.to(9).oneOf()
      nondet fee = 1.to(3).oneOf()
      action pay(sum: int): bool = balance' = balance - sum - fee
      pay(amount)
    },
  }
}
