module bank {
  type Payer = str
  type Payee = str
  var balance: str -> int
  action init = balance' = Map("ann" -> 9, "bob" -> 9)
  action send = {
    nondet payer: Payer = Set("ann", "bob").oneOf()
    nondet payee: Payee = Set("ann", "bob").oneOf()
    balance' = balance.setBy(payer, b => b - 1).setBy(payee, b => b + 1)
  }
  action step = any { send }
}
