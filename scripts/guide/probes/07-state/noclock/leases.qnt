module leases {
  type Key = str
  var live: Set[Key]

  action init = live' = Set()
  action acquire(k: Key): bool = all { not(live.contains(k)), live' = live.union(Set(k)) }
  action expire(k: Key): bool = live' = live.exclude(Set(k))

  action step = any {
    { nondet k = Set("k1", "k2").oneOf() acquire(k) },
    { nondet k = live.oneOf() expire(k) },
  }
}
