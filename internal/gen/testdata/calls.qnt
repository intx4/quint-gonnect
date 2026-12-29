/// Ways in which the arguments of an action reach a trace.
module calls {
  type Msg = Ping(int) | Nil

  var n: int

  action init = n' = 0
  action add(x: int, unused: int): bool = n' = n + x
  action sub(y: int): bool = n' = n - y
  action outer(z: int): bool = sub(z)
  action twice(f: int => bool, w: int): bool = f(w)

  /// Makes a pick of its own on one of two paths.
  action opt(x: int): bool =
    if (n % 2 == 0) { nondet r = Set(1, 2).oneOf() n' = n + x + r } else n' = n + x

  action step = any {
    // The pick c concerns no parameter.
    {
      nondet a = Set(5).oneOf()
      nondet b = Set(6).oneOf()
      nondet c = Set(8).oneOf()
      all { c > 0, add(a, b) }
    },
    // One pick for two parameters.
    { nondet a = Set(7).oneOf() add(a, a) },
    // Through a parameter of another action.
    { nondet o = Set(9).oneOf() outer(o) },
    { nondet d = Set(5).oneOf() opt(d) },
    // Quint calls this step `sub`, because arguments come first.
    { nondet e = Set(3).oneOf() twice(sub, e) },
    { nondet m = Set(Ping(4), Nil).oneOf()
      match m { | Ping(i) => { nondet y = Set(i).oneOf() sub(y) } | Nil => { nondet y = Set(0).oneOf() sub(y) } } },
  }
}
