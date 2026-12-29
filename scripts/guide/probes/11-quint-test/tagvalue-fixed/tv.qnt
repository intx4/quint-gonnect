module tv {
  type Action = Init | Set1({ label: str, value: int })
  var n: int
  var last: Action
  action init = all { n' = 0, last' = Init }
  action set1(t: str, v: int): bool = all { n' = v, last' = Set1({ label: t, value: v }) }
  action step = any { { nondet v = 1.to(3).oneOf() set1("a", v) } }
}
