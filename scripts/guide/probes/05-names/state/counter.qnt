module counter {
  var n: int
  action init = n' = 0
  action state = n' = n + 1
  action run_ = n' = n + 2
  action step = any { state, run_ }
}
