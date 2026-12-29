module mid {
  import limited(LIMIT = 5) as x from "./limited"
  action begin = x::open
  action rest = x::keep
}
