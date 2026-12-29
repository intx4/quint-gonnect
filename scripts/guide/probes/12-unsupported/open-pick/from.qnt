module from {
  var n: int
  action init = n' = 0
  action from(rs) = { nondet r = rs.oneOf() n' = r.a }
  action go = from(Set({ a: 1 }))
  action step = any { go }
}
