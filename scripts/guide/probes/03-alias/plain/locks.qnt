module locks {
  var owner: str -> str
  action init = owner' = Map()
  action acquire(p: str, k: str): bool = all {
    not(owner.keys().contains(k)),
    owner' = owner.put(k, p),
  }
  action step = any {
    {
      nondet p = Set("a", "b").oneOf()
      nondet k = Set("k1", "k2").oneOf()
      acquire(p, k)
    },
  }
}
