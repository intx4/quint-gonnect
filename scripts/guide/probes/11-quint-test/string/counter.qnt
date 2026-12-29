module counter {
  var count: int
  var lastAction: str

  action init = all { count' = 0, lastAction' = "init" }
  action reset = all { count' = 0, lastAction' = "reset" }
  action step = any { reset }

  run resetTest = init.then(reset).expect(count == 0)
}
