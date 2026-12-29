module stock {
  var pieces: int
  action fill = pieces' = 0
  action keep = pieces' = pieces
  action add = pieces' = pieces + 1
}
