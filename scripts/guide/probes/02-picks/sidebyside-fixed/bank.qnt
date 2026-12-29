module bank {
  var ann: int
  var bob: int
  action init = all { ann' = 0, bob' = 0 }
  action payBoth = all {
    { nondet toAnn = 1.to(9).oneOf() ann' = ann + toAnn },
    { nondet toBob = 1.to(9).oneOf() bob' = bob + toBob },
  }
  action step = any { payBoth }
}
