module counter {
  var n: int
  action init = n' = 2^62
  action double = n' = n * 2
  action step = any { double }
}
