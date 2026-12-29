module locks {
  type Proc = str
  type Key = str

  var owner: Key -> Proc

  action init = owner' = Map()

  action acquire(p: Proc, k: Key): bool =
    owner' = if (owner.keys().contains(k)) owner else owner.put(k, p)

  action step = any {
    { nondet p = Set("a", "b").oneOf() nondet k = Set("k1").oneOf() acquire(p, k) },
  }
}
