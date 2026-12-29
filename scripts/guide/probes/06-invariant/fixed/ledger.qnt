module ledger {
  var total: int

  action init = total' = 0
  action add = {
    nondet amount = 1.to(3).oneOf()
    all { total + amount <= 5, total' = total + amount }
  }
  action step = any { add }

  invariant withinLimit = total <= 5
}
