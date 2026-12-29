module app {
  import message.* from "./message"
  import mailbox(CAPACITY = 3) as box from "./mailbox"
  action init = box::empty
  action send = { nondet m: Message = Set(Ping, Pong).oneOf() box::post(m) }
  action step = any { send }
}
