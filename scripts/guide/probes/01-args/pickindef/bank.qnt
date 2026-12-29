module bank {
  var balance: int
  action init = balance' = 0
  def approved = { nondet score = 1.to(9).oneOf() score > 3 }
  action lend = all { approved, balance' = balance - 1 }
  action step = any { lend }
}
