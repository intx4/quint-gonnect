module bank {
  var total: int
  action init = total' = 0
  action addFee(base: int): bool = {
    nondet fee = 1.to(3).oneOf()
    total' = total + base + fee
  }
  action step = any {
    { nondet amount = Set(10, 20).oneOf() addFee(amount) },
  }
}
