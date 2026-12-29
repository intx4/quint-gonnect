module shop {
  import cart from "./cart"
  import stock from "./stock"
  action init = any { cart::empty, stock::fill }
  action addToCart = cart::add
  action addToStock = all { stock::items > 0, stock::add2 }
  action step = any { addToCart, addToStock }
}
