module bank {
  var total: int
  action init = total' = 0
  action adjust =
    if (total > 3) { nondet by = 1.to(3).oneOf() total' = total - by }
    else { nondet by = Set("small", "large").oneOf() total' = total + if (by == "small") 1 else 2 }
  action step = any { adjust }
}
