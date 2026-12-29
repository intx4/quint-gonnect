/// A turnstile. The spec remembers who is inside, to state a property about it;
/// the turnstile itself does not.
module turnstile {
  type Visitor = { name: str, vip: bool }

  var locked: bool
  var inside: Set[Visitor]

  action init = all { locked' = true, inside' = Set() }

  action insertCoin = all { locked' = false, inside' = inside }

  /// A VIP passes a locked turnstile. Anyone passing locks it again.
  action enter = {
    nondet v = tuples(Set("ann", "bob"), Set(true, false)).map(t => { name: t._1, vip: t._2 }).oneOf()
    all {
      not(locked) or v.vip,
      locked' = true,
      inside' = inside.union(Set(v)),
    }
  }

  action step = any { insertCoin, enter }

  invariant fewInside = inside.size() <= 4
}
