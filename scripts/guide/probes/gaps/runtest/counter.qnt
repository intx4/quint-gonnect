module counter {
  type Action = Init | Add({ by: int }) | Reset
  var count: int
  var lastAction: Action
  action init = all { count' = 0, lastAction' = Init }
  action add(by: int): bool = all { count' = count + by, lastAction' = Add({ by: by }) }
  action reset = all { count' = 0, lastAction' = Reset }
  action step = any { { nondet by = 1.to(5).oneOf() add(by) }, reset }
  run resetTest = init.then(reset)

  invariant small = count <= 5
  run uncheckedTest = init.then(add(2)).then(add(9))
  run checkedTest = init.then(add(2)).expect(small).then(add(9)).expect(small)
  run anyTest = { nondet by = 1.to(5).oneOf() init.then(add(by)) }
}
