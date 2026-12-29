module shapes {
  type Shape = Dot | Circle(int) | Cloud(Set[int])
  var shape: Shape
  var queue: List[int]
  var procs: Set[int]
  var sizes: Shape -> int
  action init = all {
    shape' = Circle(5),
    queue' = [2, 1],
    procs' = Set(1, 2),
    sizes' = Map(Cloud(Set(1)) -> 5),
  }
  action step = any { keep }
  action keep = all { shape' = shape, queue' = queue, procs' = procs, sizes' = sizes }
}
