/// Quint has to reject this spec, because one branch does not assign m.
module uneven {
  var n: int
  var m: int
  action init = all { n' = 0, m' = 0 }
  action one = n' = 1
  action both = all { n' = 2, m' = 2 }
  action step = any { one, both }
}
