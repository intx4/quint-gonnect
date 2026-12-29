module counter {
  var n: int
  var m: int
  action init = all { n' = 0, m' = 0 }
  action increment = n' = n + 1
  action step = any { all { increment, m' = m }, all { increment, m' = m + 1 } }
}
