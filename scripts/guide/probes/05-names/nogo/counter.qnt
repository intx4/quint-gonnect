module counter {
  var n: int
  action init = n' = 0
  action _1 = n' = n + 1
  action step = any { _1 }
}
