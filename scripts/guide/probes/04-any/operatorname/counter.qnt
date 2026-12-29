module counter {
  var n: int
  action init = n' = 0
  action add(by: int): bool = n' = n + by
  action guarded(act: int => bool): bool = n' = n + 1
  action step = any { { nondet a = 1.to(2).oneOf() guarded(add) } }
}
