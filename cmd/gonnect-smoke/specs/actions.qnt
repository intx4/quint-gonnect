/// The name that quint gives to a step.
module first_action {
  var n: int

  action init = n' = 0
  action inner(x: int): bool = n' = x
  action outer(x: int): bool = inner(x)
  val ready = n >= 0

  action step = any {
    { nondet a = Set(1).oneOf() outer(a) },
    { nondet b = Set(2).oneOf() all { ready, inner(b) } },
    { nondet c = Set(3).oneOf() if (c > 5) outer(c) else inner(c) },
  }
}

module inner_any {
  var n: int

  action init = any { start }
  action start = n' = 0
  action one = n' = 1
  action two = n' = 2
  action choose = { nondet a = Set(7).oneOf() any { one, two } }
  action step = any { choose }
}

module argument_first {
  var n: int

  action init = n' = 0
  action write(x: int): bool = n' = x
  action one = n' = 1
  action wrap(act: bool): bool = act
  action callWith(f: int => bool): bool = f(2)

  action step = any {
    wrap(one),
    callWith(write),
    callWith(x => { nondet a = Set(3).oneOf() n' = a }),
  }
}

module step_block {
  var n: int

  action init = start
  action start = n' = 0
  action step = { nondet a = Set(4).oneOf() n' = a }
}

module step_call {
  var n: int

  action init = n' = 0
  action grow = n' = 1
  action step = grow
}
