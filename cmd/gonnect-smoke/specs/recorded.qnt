/// A spec that records its own actions, for `quint test`.
module recorded {
  type Action = Init | Add({ by: int }) | Name(str) | Reset

  var n: int
  var last: Action

  action init = all { n' = 0, last' = Init }
  action add(by: int): bool = all { n' = n + by, last' = Add({ by: by }) }
  action name(word: str): bool = all { n' = n, last' = Name(word) }
  action reset = all { n' = 0, last' = Reset }
  action step = any { reset }

  run sumTest = init.then(add(2)).then(2.reps(_ => add(3))).then(name("x")).then(reset).expect(n == 0)
  run sumTestAgain = init.then(reset)
  run otherSumTest = init.then(reset)
}
