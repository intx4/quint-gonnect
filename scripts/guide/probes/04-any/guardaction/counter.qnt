module counter {
  var n: int
  action init = n' = 0
  action belowLimit = n < 5
  action increment = n' = n + 1
  action step = any { all { belowLimit, increment } }
}
