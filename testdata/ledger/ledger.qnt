/// A spec with a mistake: nothing keeps `total` within the declared limit.
module ledger {
  var total: int

  action init = total' = 0
  action add = { nondet amount = 1.to(3).oneOf() total' = total + amount }
  action step = any { add }

  invariant withinLimit = total <= 5
  invariant neverNegative = total >= 0
}
