module counters {
  import counter(START = 0) as left from "./counter"
  import counter(START = 5) as right from "./counter"
  action init = all { left::reset, right::reset }
  action growBoth = {
    nondet byLeft = 1.to(3).oneOf()
    nondet byRight = 1.to(3).oneOf()
    all { left::grow(byLeft), right::grow(byRight) }
  }
  action step = any { growBoth }
}
