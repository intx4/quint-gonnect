/// A counter that records its own last action. `quint test` does not say which
/// action it took, so replaying a `run` needs the spec to do so.
module counter {
  type Action = Init | Add({ by: int }) | Reset

  var count: int
  var lastAction: Action

  action init = all { count' = 0, lastAction' = Init }
  action add(by: int): bool = all { count' = count + by, lastAction' = Add({ by: by }) }
  action reset = all { count' = 0, lastAction' = lastAction }

  action step = any {
    { nondet by = 1.to(5).oneOf() add(by) },
    reset,
  }

  run addThenResetTest = init.then(add(2)).then(add(3)).expect(count == 5).then(reset).expect(count == 0)
}
