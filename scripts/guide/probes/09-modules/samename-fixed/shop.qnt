module shop {
  import cart from "./cart"
  import stock from "./stock"
  action init = all { cart::empty, stock::fill }
  action addToCart = all { cart::add, stock::keep }
  action addToStock = all { stock::add, cart::keep }
  action step = any { addToCart, addToStock }
}
