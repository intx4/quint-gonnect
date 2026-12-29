module bank {
  import branch(SIZE = 10) as north from "./branch"
  import branch(SIZE = 20) as south from "./branch"
  action init = all { north::begin, south::begin }
  action north_pay = all { north::pay, south::rest }
  action step = any { north_pay }
}
