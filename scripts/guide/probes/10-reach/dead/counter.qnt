module counter {
  var n: int
  action init = n' = 0
  action increment = n' = n + 1
  action reset = all { n > 1000, n' = 0 }
  action step = any { increment, reset }
}
