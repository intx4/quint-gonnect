module plain {
  var total: int
  action start = total' = 0
  action idle = total' = total
  action grow = total' = total + 1
}
