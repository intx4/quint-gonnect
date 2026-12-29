module locks {
  type Proc = str
  type Key = str
  type Result = NoResult | Acquired | Busy

  var owner: Key -> Proc
  /// What the last call returned to its caller.
  var lastResult: Result

  action init = all { owner' = Map(), lastResult' = NoResult }

  action acquire(p: Proc, k: Key): bool =
    if (owner.keys().contains(k)) all { lastResult' = Busy, owner' = owner }
    else all { lastResult' = Acquired, owner' = owner.put(k, p) }

  action step = any {
    { nondet p = Set("a", "b").oneOf() nondet k = Set("k1").oneOf() acquire(p, k) },
  }
}
