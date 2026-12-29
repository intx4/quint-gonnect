module openvar {
  var n: { a: int | t }
  action init = n' = { a: 0 }
  action add = n' = { a: n.a + 1 }
  action step = any { add }
}
