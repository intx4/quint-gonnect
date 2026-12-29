module exporting {
  const UNUSED: int

  import plain.* from "./plain"
  export plain.*
  import bank(LIMIT = 5) as b from "./bank"
  export b
}
