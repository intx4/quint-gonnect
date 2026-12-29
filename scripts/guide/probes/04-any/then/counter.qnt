module counter {
  var n: int
  action init = n' = 0
  action increment = n' = n + 1
  action double = n' = n * 2
  action step = any { increment.then(double) }
}
