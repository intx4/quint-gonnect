module branch {
  const SIZE: int
  import account(LIMIT = SIZE) as a from "./account"
  action begin = a::open
  action pay = a::deposit(1)
  action rest = a::keep
}
