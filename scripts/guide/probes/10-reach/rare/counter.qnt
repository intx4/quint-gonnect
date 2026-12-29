module counter {
  var n: int
  var last: str
  action init = all { n' = 0, last' = "init" }
  action increment = {
    nondet by = 1.to(3).oneOf()
    all { n' = n + by, last' = "increment" }
  }
  action reset = all { n > 50, n' = 0, last' = "reset" }
  action step = any { increment, reset }

  observation resetDone = last == "reset"
}
