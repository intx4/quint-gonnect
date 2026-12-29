module slots {
  var balance: int
  action init = balance' = 0
  action play = { nondet win = Set(1, 100).oneOf() balance' = balance + win }
  action step = any { play }

  observation jackpot = balance >= 100
}
