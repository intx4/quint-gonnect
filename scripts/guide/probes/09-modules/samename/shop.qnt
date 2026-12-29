module shop {
  import cart from "./cart"
  import stock from "./stock"
  action init = all { cart::empty, stock::fill }
  action step = any {
    all { cart::add, stock::keep },
    all { stock::add, cart::keep },
  }
}
