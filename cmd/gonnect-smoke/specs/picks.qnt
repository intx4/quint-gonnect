/// The nondet picks that quint records for a step.
module only_taken {
  var n: int

  action init = n' = 0
  action write(x: int): bool = n' = x
  action clear = n' = 0

  action step = any {
    // Three branches that never happen: a guard before the action, one after
    // it, and a literal.
    { nondet a = Set(1).oneOf() all { a > 1, write(a) } },
    { nondet c = Set(1).oneOf() all { write(c), c > 1 } },
    { nondet c = Set(1).oneOf() all { false, write(c) } },
    { nondet b = Set(2).oneOf() write(b) },
    clear,
  }
}

module some_paths {
  var n: int

  action init = n' = 0
  action flip(x: int): bool =
    if (n == 0) { nondet b = Set(2).oneOf() n' = x + b } else n' = 0
  action step = any { { nondet a = Set(1).oneOf() flip(a) } }
}

module by_variant {
  type Msg = Num(int) | Nil
  var n: int
  var msg: Msg

  action init = all { n' = 0, msg' = Nil }
  action react = match msg {
    | Num(i) => { nondet a = Set(1).oneOf() all { n' = a, msg' = Nil } }
    | Nil => { nondet b = Set(2).oneOf() all { n' = b, msg' = Num(5) } }
  }
  action step = any { react }
}

module computed {
  var n: int

  action init = n' = 0
  action write(x: int): bool = n' = x
  action step = any { { nondet a = Set(n + 1).oneOf() write(a) } }
}

module random {
  var n: int

  action init = n' = 0
  action write(x: int): bool = n' = x
  action step = any { { nondet a = 1.to(1000000).oneOf() write(a) } }
}

module same_name {
  var n: int
  var m: int

  action init = all { n' = 0, m' = 0 }
  action nested = { nondet a = Set(1).oneOf() { nondet a = Set(2).oneOf() all { n' = a, m' = 0 } } }
  action beside = all { { nondet a = Set(3).oneOf() n' = a }, { nondet a = Set(4).oneOf() m' = a } }
  action into(v: int, f: int => bool): bool = { nondet a = Set(v).oneOf() f(a) }
  action twice = all { into(5, x => n' = x), into(6, x => m' = x) }
  action step = any { nested, beside, twice }
}

module calls {
  type Low = int
  type High = int
  var n: int

  action init = n' = 0
  /// Adds two numbers.
  action add(low: Low, high: High): bool = n' = low + high
  action step = any {
    { nondet a = Set(1).oneOf() nondet b = Set(2).oneOf() add(a, b) },
    { nondet c = Set(3).oneOf() add(c, c) },
  }
}
