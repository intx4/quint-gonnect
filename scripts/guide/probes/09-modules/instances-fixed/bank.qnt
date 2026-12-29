module bank {
  import account(LIMIT = 10) as north from "./account"
  import account(LIMIT = 20) as south from "./account"

  action init = all { north::open, south::open }

  action north_deposit(amount) = all { north::deposit(amount), south::keep }
  action south_deposit(amount) = all { south::deposit(amount), north::keep }

  action step = any {
    { nondet amount = 1.to(3).oneOf() north_deposit(amount) },
    { nondet amount = 1.to(3).oneOf() south_deposit(amount) },
  }
}
