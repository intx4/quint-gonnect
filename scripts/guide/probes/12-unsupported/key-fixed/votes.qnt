module votes {
  type Node = str
  var count: Set[{ quorum: Set[Node], votes: int }]
  action init = count' = Set()
  action vote = {
    nondet quorum = Set("a", "b").powerset().oneOf()
    count' = count.filter(c => c.quorum != quorum).union(Set({ quorum: quorum, votes: 1 }))
  }
  action step = any { vote }
}
