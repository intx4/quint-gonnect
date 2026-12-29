module shop {
  import stock as s from "./stock"
  action init = s::init
  action step = any { s::sell, s::restock }

  observation soldOut = s::soldOut
}
