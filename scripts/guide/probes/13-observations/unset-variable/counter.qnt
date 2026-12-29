module counter {
  var n: int
  var limit: int

  action init = n' = 0
  action increment = n' = n + 1
  action step = any { increment }

  observation atLimit = n == limit
}
