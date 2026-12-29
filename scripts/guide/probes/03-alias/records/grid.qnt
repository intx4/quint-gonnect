module grid {
  type Point = { x: int, y: int }
  type Offset = { x: int, y: int }
  var at: Point
  action init = at' = { x: 0, y: 0 }
  action jump(base: Point, by: Offset): bool = at' = { x: base.x + by.x, y: base.y + by.y }
  action step = any {
    {
      nondet base: Point = Set({ x: 0, y: 1 }, { x: 1, y: 0 }).oneOf()
      nondet by: Offset = Set({ x: 0, y: 2 }).oneOf()
      jump(base, by)
    },
  }
}
