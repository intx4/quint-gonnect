module counter {
  var n: int
  action init = n' = 0
  action increment = n' = if (n < 1000) n + 1 else 0
  action step = any { increment }
}
