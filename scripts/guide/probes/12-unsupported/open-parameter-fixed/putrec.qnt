module putrec {
  type R = { a: int }
  var n: int
  action init = n' = 0
  action putrec(r: R): bool = n' = r.a
  action step = any { { nondet r = Set({ a: 1 }).oneOf() putrec(r) } }
}
