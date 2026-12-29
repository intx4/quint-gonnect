module stock {
  var items: int
  action fill = items' = 0
  action keep = items' = items
  action add2 = items' = items + 1
}
