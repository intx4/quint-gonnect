module cart {
  var items: int
  action empty = items' = 0
  action keep = items' = items
  action add = items' = items + 1
}
