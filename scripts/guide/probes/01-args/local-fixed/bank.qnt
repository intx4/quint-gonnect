module bank {
  var balance: int
  action init = balance' = 0
  action pay(sum: int, fee: int): bool = balance' = balance - sum - fee
  action step = any {
    {
      nondet amount = 1.to(9).oneOf()
      nondet fee = 1.to(3).oneOf()
      pay(amount, fee)
    },
  }
}
