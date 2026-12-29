module bank {
  var balance: int
  action init = balance' = 0
  def approved(score: int): bool = score > 3
  action lend = {
    nondet score = 1.to(9).oneOf()
    all { approved(score), balance' = balance - 1 }
  }
  action step = any { lend }
}
