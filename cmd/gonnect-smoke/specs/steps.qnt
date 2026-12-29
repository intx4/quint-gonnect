/// Which steps a trace has, and which variables a state has.
module endless {
  var n: int
  action init = n' = 0
  action grow = n' = n + 1
  action step = any { grow }
}

module blocked {
  var n: int
  action init = n' = 0
  action grow = all { n < 2, n' = n + 1 }
  action step = any { grow }
}

module unassigned {
  var n: int
  var m: int
  // Quint carries out the argument, but its effect system overlooks it.
  action finish(done: bool): bool = n' = n + 1
  action init = all { n' = 0, m' = 0 }
  action mark = finish(m' = 1)
  action skip = n' = n + 1
  action step = any { if (n == 0) mark else skip }
}

module untouched {
  var n: int
  var unused: int
  action init = n' = 0
  action grow = n' = 1
  action step = any { grow }
}
