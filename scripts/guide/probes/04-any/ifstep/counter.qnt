module counter {
  var n: int
  action init = n' = 0
  action change = if (n > 3) n' = 0 else n' = n + 1
  action step = if (n > 3) n' = 0 else change
}
