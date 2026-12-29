module counter {
  var n: int
  action init = n' = 0
  action add = n' = n + 1
  action step = any { add }
}
