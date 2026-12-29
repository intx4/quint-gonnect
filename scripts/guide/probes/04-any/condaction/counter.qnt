module counter {
  var n: int
  action init = n' = 0
  action belowLimit = n < 5
  action increment = all { n > 9 or belowLimit, n' = n + 1 }
  action step = any { increment }
}
