module counter {
  type Action = Init | Add | Reset
  var count: int
  var lastAction: Action
  action init = all { count' = 0, lastAction' = Init }
  action add = all { count' = count + 1, lastAction' = Add }
  action reset = all { count' = 0, lastAction' = Reset }
  action step = any { add, reset }
}
