module mailbox {
  import message.* from "./message"
  const CAPACITY: int
  var messages: Set[Message]
  action empty = messages' = Set()
  action post(msg) = all { messages.size() < CAPACITY, messages' = messages.union(Set(msg)) }
}
