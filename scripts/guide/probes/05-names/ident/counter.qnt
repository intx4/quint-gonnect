module counter {
  type Msg = { _1x: int }
  var n: Msg
  action init = n' = { _1x: 0 }
  action add = n' = { _1x: 1 }
  action step = any { add }
}
