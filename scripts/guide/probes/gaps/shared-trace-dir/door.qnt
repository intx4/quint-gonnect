module door {
  var open: bool
  action init = open' = false
  action toggle = open' = not(open)
  action step = any { toggle }
}
