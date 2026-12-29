/// Quint has to reject this spec, because one step assigns two variables that
/// have the same name in traces.
module clash {
  import cart as c
  import stock as s
  action init = all { c::start, s::start }
  action step = all { c::start, s::start }
}

module cart {
  var n: int
  action start = n' = 0
}

module stock {
  var n: int
  action start = n' = 0
}
