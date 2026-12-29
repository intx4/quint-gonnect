module plain {
  type Kind = Low | High
  type Amount = int

  var total: int
  var kind: Kind

  action start = all { total' = 0, kind' = Low }
  action add(by: Amount): bool = all { total' = total + by, kind' = High }
  action grow = { nondet by = Set(1, 2).oneOf() add(by) }
}
