module shapes {
  import plain.* from "./plain"
  import plain as p from "./plain"
  import limited(LIMIT = 10) as north from "./limited"
  import limited(LIMIT = 20).* from "./limited"
  import mid from "./mid"

  action init = all { p::start, north::open, open, mid::begin }
  action northDeposit(amount) = all { north::deposit(amount), keep, mid::rest, idle }
  action localDeposit(amount) = all { deposit(amount), north::keep, mid::rest, idle }
  action growPlain = all { p::grow, north::keep, keep, mid::rest }
  action step = any {
    { nondet n = 1.to(3).oneOf() northDeposit(n) },
    { nondet n = 1.to(3).oneOf() localDeposit(n) },
    growPlain,
  }
}
