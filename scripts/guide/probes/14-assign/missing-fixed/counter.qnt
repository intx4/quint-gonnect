module counter {
  var n: int
  var limit: int
  action init = all { n' = 0, limit' = 5 }
  action increment = all { n < 5, n' = n + 1, limit' = limit }
  action step = any { increment }
}
