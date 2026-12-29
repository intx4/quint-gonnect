module counter {
  type Action = Init | Add | Reset
  var count: int
  var lastAction: Action
  action init = all { count' = 0, lastAction' = Init }
  action change = {
    nondet a = Set(Add, Reset).oneOf()
    all { count' = if (a == Add) count + 1 else 0, lastAction' = a }
  }
  action step = any { change }
}
