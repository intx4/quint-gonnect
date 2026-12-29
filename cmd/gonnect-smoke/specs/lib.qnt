/// Modules that the other specs import.
module plain {
  var n: int
  action start = n' = 0
  action grow = { nondet a = Set(1).oneOf() n' = a }
}

module limited {
  const LIMIT: int
  var n: int
  action init = n' = 0
  action fill = { nondet a = Set(LIMIT).oneOf() n' = a }
  action step = any { fill }
}
