/// A shopping cart. It shares the type name `Product` with stock.qnt.
module cart {
  type Product = str
  pure val ITEMS = Set("pen", "cup")

  var items: Product -> int

  action init = items' = ITEMS.mapBy(_ => 0)

  action add(product: Product): bool = items' = items.setBy(product, n => n + 1)

  action clear = items' = ITEMS.mapBy(_ => 0)

  action step = any {
    { nondet product = ITEMS.oneOf() add(product) },
    clear,
  }
}
