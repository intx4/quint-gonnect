/// Only the steps of `add` assign `last`.
module partial {
  type Action = Init | Add | Sub
  var total: int
  var last: Action

  /// Quint evaluates the argument, but its effect system overlooks it.
  action finish(done: bool): bool = total' = total + 1
  action init = all { total' = 0, last' = Init }
  action add = finish(last' = Add)
  action sub = total' = total - 1
  action step = any { add, sub }
}
