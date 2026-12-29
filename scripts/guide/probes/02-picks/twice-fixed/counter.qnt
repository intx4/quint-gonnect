module counter {
  const START: int
  var n: int
  action reset = n' = START
  action grow(by: int): bool = n' = n + by
}
