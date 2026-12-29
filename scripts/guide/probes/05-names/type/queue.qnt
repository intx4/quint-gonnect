module queue {
  type Job = { id: int }
  var jobs: Set[Job]
  action init = jobs' = Set()
  action job = { nondet id = 1.to(3).oneOf() jobs' = jobs.union(Set({ id: id })) }
  action step = any { job }
}
