module stock {
  var items: int
  action init = items' = 3
  action sell = all { items > 0, items' = items - 1 }
  action restock = items' = 3

  observation soldOut = items == 0
}
