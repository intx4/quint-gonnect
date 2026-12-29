module counter {
  var n: int
  action init = n' = 0
  action reset = all { n > 3, n' = 0 }
  action change = all { n <= 3, n' = n + 1 }
  action step = any { reset, change }
}
