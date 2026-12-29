module counter {
  var n: int
  action init = n' = 0
  action increment = n' = n + 1
  action step = any { increment }

  observation a::b = n == 5
}
