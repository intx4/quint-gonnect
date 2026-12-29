module queue {
  var jobs: Set[int]
  action init = jobs' = Set()
  action submit = { nondet id = 1.to(3).oneOf() jobs' = jobs.union(Set(id)) }
  action step = any { submit }
}
