module counter {
  var n: int
  var log: int
  action init = all { n' = 0, log' = 0 }
  action audit = log' = log + 1
  action increment = all { n' = n + 1, audit }
  action reset = all { n' = 0, audit }
  action step = any {
    increment,
    reset,
  }
}
