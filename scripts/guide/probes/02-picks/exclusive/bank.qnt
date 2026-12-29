module bank {
  var open: bool
  var ann: int
  var bob: int
  action init = all { open' = true, ann' = 0, bob' = 0 }
  action pay = all {
    open' = not(open),
    if (open) { nondet amount = 1.to(9).oneOf() ann' = ann + amount } else ann' = ann,
    if (open) bob' = bob else { nondet amount = 1.to(9).oneOf() bob' = bob + amount },
  }
  action step = any { pay }
}
