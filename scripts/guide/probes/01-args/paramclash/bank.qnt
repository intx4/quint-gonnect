module bank {
  var total: int
  action init = total' = 0
  action deposit(amount: int): bool = {
    nondet amount = 1.to(3).oneOf()
    total' = total + amount
  }
  action step = any { { nondet n = 1.to(3).oneOf() deposit(n) } }
}
