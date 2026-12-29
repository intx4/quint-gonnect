/// The stock of a shop. It shares the type name `Product` with cart.qnt.
module stock {
  type Product = str

  var left: Product -> int

  action init = left' = Map("pen" -> 3, "cup" -> 1)

  action sell(product: Product): bool = all {
    left.get(product) > 0,
    left' = left.setBy(product, n => n - 1),
  }

  action restock = left' = Map("pen" -> 3, "cup" -> 1)

  action step = any {
    { nondet product = Set("pen", "cup").oneOf() sell(product) },
    restock,
  }
}
