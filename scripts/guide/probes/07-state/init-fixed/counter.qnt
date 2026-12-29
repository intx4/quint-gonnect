module counter {
  var n: int
  action init = { nondet start = Set(5).oneOf() n' = start }
  action increment = n' = n + 1
  action step = any { increment }
}
