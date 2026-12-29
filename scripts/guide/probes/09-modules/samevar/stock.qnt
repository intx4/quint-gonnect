module stock {
  var items: int
  action fill = items' = 0
  action keep = items' = items
  action add = items' = items + 1
}
