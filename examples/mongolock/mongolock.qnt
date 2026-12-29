// -*- mode: Bluespec; -*-

/// A lease lock on a document store, with lazy expiry.
///
/// A lock is one document per key. Nothing deletes an expired document in the
/// background: `acquire` takes it over when its lease has passed. `release`
/// leaves the document alone if another process has taken it over.
module mongolock {
  type Proc = str
  type Key = str

  pure val PROCS = Set("a", "b")
  pure val KEYS = Set("k")
  pure val TTL = 2
  pure val MAX_TIME = 6

  type Result = NoResult | Acquired | Busy | Released | NotFound

  /// What a process got back from a successful `acquire`.
  type Handle = { proc: Proc, key: Key, expiresAt: int }

  /// The shared clock.
  var now: int
  /// The collection: key -> lease expiry of its document.
  var store: Key -> int
  /// Handles that processes have not released yet.
  var handles: Set[Handle]
  /// What the last call returned to its caller.
  var lastResult: Result

  def isLive(k: Key): bool = store.keys().contains(k) and store.get(k) > now

  /// The document of `h` is still there. Its expiry identifies it: a later lease
  /// on the same key starts when this one has passed, so it expires later.
  def isStored(h: Handle): bool = store.keys().contains(h.key) and store.get(h.key) == h.expiresAt

  action init = all {
    now' = 0,
    store' = Map(),
    handles' = Set(),
    lastResult' = NoResult,
  }

  action acquire(p: Proc, k: Key): bool =
    if (isLive(k)) all {
      lastResult' = Busy,
      store' = store,
      handles' = handles,
      now' = now,
    } else all {
      lastResult' = Acquired,
      store' = store.put(k, now + TTL),
      handles' = handles
        .filter(h => not(h.proc == p and h.key == k))
        .union(Set({ proc: p, key: k, expiresAt: now + TTL })),
      now' = now,
    }

  action release(h: Handle): bool = all {
    lastResult' = if (isStored(h)) Released else NotFound,
    store' = if (isStored(h)) store.mapRemove(h.key) else store,
    handles' = handles.exclude(Set(h)),
    now' = now,
  }

  action tick = all {
    now < MAX_TIME,
    now' = now + 1,
    store' = store,
    handles' = handles,
    lastResult' = NoResult,
  }

  action step = any {
    {
      nondet p = PROCS.oneOf()
      nondet k = KEYS.oneOf()
      acquire(p, k)
    },
    all {
      handles.size() > 0,
      { nondet h = handles.oneOf() release(h) },
    },
    tick,
  }

  def mapRemove(m: a -> b, k: a): a -> b =
    m.keys().exclude(Set(k)).mapBy(x => m.get(x))

  /// No two processes hold an unexpired lease on the same key.
  invariant mutex = KEYS.forall(k =>
    handles.filter(h => h.key == k and h.expiresAt > now).map(h => h.proc).size() <= 1
  )

  /// A process has just acquired a key while another one still has a handle from
  /// an expired lease on it.
  observation takeover = lastResult == Acquired and handles.exists(old =>
    old.expiresAt <= now and handles.exists(h =>
      h.key == old.key and h.proc != old.proc and isStored(h) and isLive(h.key)
    )
  )

  /// A process has just released a lease that it had lost, while the document of
  /// the process that took the lock over is still there.
  observation staleRelease = lastResult == NotFound and handles.exists(h => isStored(h))
}
