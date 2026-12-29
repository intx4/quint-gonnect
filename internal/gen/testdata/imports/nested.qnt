/// Imports other modules, once with and once without constants.
module nested {
  const SIZE: int

  import plain.* from "./plain"
  import bank(LIMIT = SIZE) as b from "./bank"

  var rounds: int

  action begin = all { start, b::init, rounds' = 0 }
  action round = all { grow, b::spend, rounds' = rounds + 1 }
}
