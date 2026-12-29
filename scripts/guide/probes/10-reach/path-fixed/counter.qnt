module counter {
  var n: int
  action init = n' = 0
  action increment = all { n < 10, n' = n + 1 }
  action wrap = all { n >= 10, n' = 0 }
  action step = any { increment, wrap }
}
