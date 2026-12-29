module grid {
  type Point = { x: int, y: int }
  type Offset = { dx: int, dy: int }
  var at: Point
  action init = at' = { x: 0, y: 0 }
  action jump(base: Point, by: Offset): bool = at' = { x: base.x + by.dx, y: base.y + by.dy }
  action step = any {
    {
      nondet base: Point = Set({ x: 0, y: 1 }, { x: 1, y: 0 }).oneOf()
      nondet by: Offset = Set({ dx: 0, dy: 2 }).oneOf()
      jump(base, by)
    },
  }
}
