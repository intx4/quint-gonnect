module bank {
  var balance: str -> int
  action init = balance' = Map("ann" -> 9, "bob" -> 9)
  action send = {
    nondet payer = Set("ann", "bob").oneOf()
    nondet payee = Set("ann", "bob").oneOf()
    balance' = balance.setBy(payer, b => b - 1).setBy(payee, b => b + 1)
  }
  action step = any { send }
}
