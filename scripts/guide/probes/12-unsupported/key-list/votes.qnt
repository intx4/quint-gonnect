module votes {
  type Node = str
  var count: List[Node] -> int
  action init = count' = Map()
  action vote = {
    nondet quorum = Set(["a"], ["a", "b"]).oneOf()
    count' = count.put(quorum, 1)
  }
  action step = any { vote }
}
