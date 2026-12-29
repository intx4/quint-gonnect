module bank {
  import account(LIMIT = 10) as north from "./account"
  import account(LIMIT = 20) as south from "./account"

  action init = all { north::open, south::open }

  action step = any {
    { nondet amount = 1.to(3).oneOf() all { north::deposit(amount), south::keep } },
    { nondet amount = 1.to(3).oneOf() all { south::deposit(amount), north::keep } },
  }
}
