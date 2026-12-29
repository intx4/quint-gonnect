module counter {
  var n: int
  action init = n' = 0
  action reset = n' = 0
  action step = any {
    n' = n + 1,
    reset,
  }
}
