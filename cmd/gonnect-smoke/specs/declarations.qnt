/// Invariants and observations, and where a run finds them.
module counting {
  var n: int
  action init = n' = 0
  action grow = n' = n + 1
  action step = any { grow }
  invariant natural = n >= 0
  observation three = n == 3
  observation never = n < 0
}

module broken {
  var n: int
  action init = n' = 0
  action grow = n' = n + 1
  action step = any { grow }
  invariant low = n < 2
  invariant natural = n >= 0
  observation six = n == 6
}

module crashing {
  var n: int
  action init = n' = 0
  action grow = n' = n + 1
  action step = any { grow }
  invariant inBounds = [1, 2][n] > 0
}

module rare {
  var n: int
  action init = n' = 0
  action jump = { nondet a = 1.to(1000).oneOf() n' = a }
  action step = any { jump }
  observation large = n > 995
}

module checked {
  var n: int
  action start = n' = 0
  action grow = n' = n + 1
  invariant low = n < 2
  observation high = n > 2
}

module checked_instance {
  const LIMIT: int
  var n: int
  action start = n' = 0
  action grow = n' = n + 1
  invariant low = n < LIMIT
  observation high = n > LIMIT
}

module exports {
  import checked.*
  export checked.*
}

module by_import {
  import checked.*
  action init = start
  action step = any { grow }
}

module by_single_import {
  import checked.low
  import checked.high
  import checked.start
  import checked.grow
  action init = start
  action step = any { grow }
}

module by_export {
  import exports.*
  action init = start
  action step = any { grow }
}

module by_instance {
  import checked_instance(LIMIT = 2).*
  action init = start
  action step = any { grow }
}

module qualified {
  import checked as p
  import checked_instance(LIMIT = 2) as q
  action init = all { p::start, q::start }
  action grow = all { p::grow, q::grow }
  action step = any { grow }
}

module colons {
  var n: int
  action init = n' = 0
  action grow = n' = n + 1
  action step = any { grow }
  invariant a::b = n < 2
}
