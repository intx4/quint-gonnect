module bank {
  var total: int
  action init = total' = 0
  action addFee(base: int): bool = {
    nondet amount = 1.to(3).oneOf()
    total' = total + base + amount
  }
  action step = any {
    { nondet amount = Set(10, 20).oneOf() addFee(amount) },
  }
}
