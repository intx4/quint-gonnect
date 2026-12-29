module counter {
  var r: { a_b: int, aB: int }
  action init = r' = { a_b: 0, aB: 0 }
  action add = r' = { a_b: 1, aB: 0 }
  action step = any { add }
}
