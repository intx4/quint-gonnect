module seats {
  type Option[a] = Some(a) | None
  var seats: Option[int] -> str
  action init = seats' = Map(Some(1) -> "ann")
  action keep = seats' = seats
  action step = any { keep }
}
