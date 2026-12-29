module account {
  const LIMIT: int
  var balance: int
  action open = balance' = 0
  action keep = balance' = balance
  action deposit(amount: int): bool = all {
    balance + amount <= LIMIT,
    balance' = balance + amount,
  }
}
