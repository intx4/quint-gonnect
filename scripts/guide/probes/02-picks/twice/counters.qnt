module counters {
  import counter(START = 0) as left from "./counter"
  import counter(START = 5) as right from "./counter"
  action init = all { left::reset, right::reset }
  action growBoth = all { left::grow, right::grow }
  action step = any { growBoth }
}
