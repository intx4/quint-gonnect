module counter {
  const START: int
  var n: int
  action reset = n' = START
  action grow = { nondet by = 1.to(3).oneOf() n' = n + by }
}
