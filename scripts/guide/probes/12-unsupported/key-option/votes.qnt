module votes {
  type Option[a] = Some(a) | None
  var count: Option[str] -> int
  action init = count' = Map()
  action vote = {
    nondet quorum = Set(Some("a"), None).oneOf()
    count' = count.put(quorum, 1)
  }
  action step = any { vote }
}
