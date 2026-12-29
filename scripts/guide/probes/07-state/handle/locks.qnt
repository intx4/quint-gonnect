module locks {
  type Proc = str
  type Key = str
  type Handle = { proc: Proc, key: Key }

  /// Handles that processes have not released yet.
  var handles: Set[Handle]

  action init = handles' = Set()

  action acquire(p: Proc, k: Key): bool = all {
    handles.forall(h => h.key != k),
    handles' = handles.union(Set({ proc: p, key: k })),
  }

  action release(h: Handle): bool = handles' = handles.exclude(Set(h))

  action step = any {
    { nondet p = Set("a", "b").oneOf() nondet k = Set("k1").oneOf() acquire(p, k) },
    all {
      handles.size() > 0,
      { nondet h = handles.oneOf() release(h) },
    },
  }
}
