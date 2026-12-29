module counter {
  var n: int
  action init = n' = 0
  action step = { nondet by = 1.to(3).oneOf() n' = n + by }
}
