module counter {
  var n: int
  var wrapped: bool

  action init = all { n' = 0, wrapped' = false }
  action increment =
    if (n < 1000) all { n' = n + 1, wrapped' = false }
    else all { n' = 0, wrapped' = true }

  action step = any { increment }

  observation wrap = wrapped
}
