module bank {
  var balance: int
  var fees: int
  action init = all { balance' = 0, fees' = 0 }
  action deposit(amount: int, fee: int): bool = all { balance' = balance + amount, fees' = fees + fee }
  action step = any {
    {
      nondet amount = 1.to(9).oneOf()
      nondet fee = 1.to(3).oneOf()
      deposit(amount, fee)
    },
  }
}
