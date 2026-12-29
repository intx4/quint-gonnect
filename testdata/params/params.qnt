/// Two calls of `add` name their picks differently, and a third passes values
/// that only a nondet over a singleton set gets into the trace.
module params {
  type Name = str

  var n: int
  var who: Name

  action init = all { n' = 0, who' = "" }
  action add(name: Name, amount: int): bool = all { n' = n + amount, who' = name }

  action step = any {
    {
      nondet who2 = Set("a", "b").oneOf()
      nondet delta = Set(1, 2).oneOf()
      add(who2, delta)
    },
    {
      nondet delta = Set(3).oneOf()
      nondet other = Set("c").oneOf()
      add(other, delta)
    },
    {
      nondet name = Set("d").oneOf()
      nondet amount = Set(n + 1).oneOf()
      add(name, amount)
    },
  }
}
