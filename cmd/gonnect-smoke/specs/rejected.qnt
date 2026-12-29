/// Specs that gonnect-gen rejects because of what quint makes of them.
module bad_argument {
  var n: int
  action init = n' = 0
  action add(by: int): bool = n' = n + by
  action step = any { add(n + 1) }
}

module two_holders {
  import holder(SIZE = 1) as u
  import holder(SIZE = 2) as v
  action init = all { u::begin, v::begin }
  action step = all { u::fill, v::fill }
}

module holder {
  const SIZE: int
  import limited(LIMIT = 3) as x from "./lib"
  var m: int
  action begin = all { x::init, m' = 0 }
  action fill = all { x::n' = SIZE, m' = SIZE }
}
