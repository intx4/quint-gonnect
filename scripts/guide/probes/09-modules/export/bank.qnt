module bank {
  import setup.* from "./setup"
  action init = all { b::open }
  action pay = b::deposit(1)
  action step = any { pay }
}
