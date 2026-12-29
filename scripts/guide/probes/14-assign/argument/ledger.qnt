module ledger {
  type Last = NoCall | Add | Sub
  var total: int
  var last: Last
  action init = all { total' = 0, last' = NoCall }
  action finish(done: bool): bool = total' = total + 1
  action add = finish(last' = Add)
  action sub = total' = total - 1
  action step = any { add, sub }
}
