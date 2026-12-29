module bank {
  var ann: int
  var bob: int
  action init = all { ann' = 0, bob' = 0 }
  action payBoth = all {
    { nondet amount = 1.to(9).oneOf() ann' = ann + amount },
    { nondet amount = 1.to(9).oneOf() bob' = bob + amount },
  }
  action step = any { payBoth }
}
