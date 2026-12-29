module locks {
  type Proc = str
  type Key = str

  var owner: Key -> Proc

  action init = owner' = Map()

  action acquire(p: Proc, k: Key): bool = all {
    not(owner.keys().contains(k)),
    owner' = owner.put(k, p),
  }

  action release(p: Proc, k: Key): bool =
    owner' = owner.keys().filter(o => not(o == k and owner.get(o) == p)).mapBy(o => owner.get(o))

  action step = any {
    { nondet p = Set("a", "b").oneOf() nondet k = Set("k1").oneOf() acquire(p, k) },
    { nondet p = Set("a", "b").oneOf() nondet k = Set("k1").oneOf() release(p, k) },
  }
}
