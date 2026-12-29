module from {
  type R = { a: int }
  var n: int
  action init = n' = 0
  action from(rs) = { nondet r: R = rs.oneOf() n' = r.a }
  action go = from(Set({ a: 1 }))
  action step = any { go }
}
