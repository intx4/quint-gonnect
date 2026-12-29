module counter {
  var n: int
  var log: int
  action init = all { n' = 0, log' = 0 }
  action audit = log' = log + 1
  action increment = n' = n + 1
  action reset = n' = 0
  action step = any {
    all { audit, increment },
    all { audit, reset },
  }
}
