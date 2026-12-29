module ledger {
  type Last = NoCall | Add | Sub
  var total: int
  var last: Last
  action init = all { total' = 0, last' = NoCall }
  action finish = total' = total + 1
  action add = all { finish, last' = Add }
  action sub = all { total' = total - 1, last' = Sub }
  action step = any { add, sub }
}
