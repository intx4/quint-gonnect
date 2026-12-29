module counter {
  var n: int
  var turns: int
  action init = all { n' = 0, turns' = 0 }
  action increment = n' = n + 1
  action step = any { all { increment, turns' = turns + 1 } }
}
