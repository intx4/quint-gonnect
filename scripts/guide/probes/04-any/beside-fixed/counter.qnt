module counter {
  var n: int
  var turns: int
  action init = all { n' = 0, turns' = 0 }
  action increment = all { n' = n + 1, turns' = turns + 1 }
  action step = any { increment }
}
