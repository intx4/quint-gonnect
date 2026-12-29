module votes {
  type Node = str
  var count: (Node -> int) -> int
  action init = count' = Map()
  action vote = {
    nondet quorum = Set("a", "b").setOfMaps(Set(1, 2)).oneOf()
    count' = count.put(quorum, 1)
  }
  action step = any { vote }
}
