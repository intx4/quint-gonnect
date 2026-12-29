module mailbox {
  const CAPACITY: int
  var messages: Set[m]
  action empty = messages' = Set()
  action post(msg) = all { messages.size() < CAPACITY, messages' = messages.union(Set(msg)) }
}
