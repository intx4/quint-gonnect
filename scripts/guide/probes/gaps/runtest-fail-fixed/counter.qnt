module counter {
  type Action = Init | Add({ by: int }) | AddRefused({ by: int })
  var count: int
  var lastAction: Action
  action init = all { count' = 0, lastAction' = Init }
  action add(by: int): bool = all { by <= 5, count' = count + by, lastAction' = Add({ by: by }) }
  action addRefused(by: int): bool = all { by > 5, count' = count, lastAction' = AddRefused({ by: by }) }
  action step = any { { nondet by = 1.to(9).oneOf() any { add(by), addRefused(by) } } }
  run refusedTest = init.then(add(2)).then(addRefused(9))
}
