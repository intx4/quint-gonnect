module counter {
  var n: int
  action init = true
  action idle = true
  action step = any { idle }
}
