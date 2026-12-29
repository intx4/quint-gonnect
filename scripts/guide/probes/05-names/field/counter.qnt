module counter {
  var last_value: int
  var lastValue: int
  action init = all { last_value' = 0, lastValue' = 0 }
  action add = all { last_value' = last_value + 1, lastValue' = lastValue + 1 }
  action step = any { add }
}
