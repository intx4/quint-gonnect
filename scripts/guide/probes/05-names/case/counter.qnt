module counter {
  var n: int
  action init = n' = 0
  action add_one = n' = n + 1
  action addOne = n' = n + 1
  action step = any { add_one, addOne }
}
