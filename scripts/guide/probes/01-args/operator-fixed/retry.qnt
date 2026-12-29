module retry {
  var n: int
  action init = n' = 0
  action add(by: int): bool = n' = n + by
  action withLimit(limit: int, act: int => bool): bool = all { n < limit, act(limit) }

  action addOnce = { nondet limit = Set(5).oneOf() withLimit(limit, add) }
  action addInline = { nondet limit = Set(6).oneOf() withLimit(limit, x => n' = n + x) }

  action step = any { addOnce, addInline }
}
