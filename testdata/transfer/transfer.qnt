/// The two picks of `send` share a type, so a driver could confuse them.
module transfer {
  pure val PEOPLE = Set("ann", "bob")

  var balances: str -> int

  action init = balances' = Map("ann" -> 5, "bob" -> 5)

  action send = {
    nondet payer = PEOPLE.oneOf()
    nondet payee = PEOPLE.oneOf()
    all {
      payer != payee,
      balances.get(payer) > 0,
      balances' = balances.setBy(payer, b => b - 1).setBy(payee, b => b + 1),
    }
  }

  action step = any { send }
}
