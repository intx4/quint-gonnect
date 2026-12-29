module votes {
  type Node = str
  var count: Set[Node] -> int
  action init = count' = Map()
  action vote = {
    nondet quorum = Set("a", "b").powerset().oneOf()
    count' = count.put(quorum, 1)
  }
  action step = any { vote }
}
