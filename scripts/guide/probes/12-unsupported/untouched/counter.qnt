module counter {
  var n: int
  var unused: int
  action init = n' = 0
  action increment = n' = n + 1
  action step = any { increment }
}
