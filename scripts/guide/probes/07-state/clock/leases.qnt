module leases {
  type Key = str
  pure val TTL = 2
  /// The shared clock.
  var now: int
  var expiresAt: Key -> int

  action init = all { now' = 0, expiresAt' = Map() }
  action acquire(k: Key): bool = all {
    not(expiresAt.keys().contains(k)) or expiresAt.get(k) <= now,
    expiresAt' = expiresAt.put(k, now + TTL),
    now' = now,
  }
  action tick = all { now' = now + 1, expiresAt' = expiresAt }

  action step = any {
    { nondet k = Set("k1", "k2").oneOf() acquire(k) },
    tick,
  }
}
