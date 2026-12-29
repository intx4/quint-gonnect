module counter {
  var n: int
  action init = n' = 5
  action increment = n' = n + 1
  action step = any { increment }
}
