/// One value of every type that the generator supports.
module values {
  type Option[a] = Some(a) | None
  type Color = Red | Green
  type Job = { id: int, name: str }
  type Shape = Dot | Circle(int) | Box({ w: int, h: int }) | Tinted(Color) | Tagged(Job)

  var negative: int
  var largest: int
  var word: str
  var flag: bool
  var color: Color
  var job: Job
  var shapes: List[Shape]
  var empty: List[int]
  var nested: Set[Set[int]]
  var pair: (int, str)
  var triple: (int, bool, str)
  var some: Option[int]
  var none: Option[int]
  var byPair: (int, str) -> int
  var byJob: Job -> Color

  action init = all {
    negative' = -3,
    largest' = 9223372036854775807,
    word' = "due è",
    flag' = true,
    color' = Green,
    job' = { id: 1, name: "a" },
    shapes' = [Dot, Circle(2), Box({ w: 3, h: 4 }), Tinted(Red), Tagged({ id: 5, name: "b" })],
    empty' = [],
    nested' = Set(Set(1)),
    pair' = (6, "c"),
    triple' = (7, false, "d"),
    some' = Some(8),
    none' = None,
    byPair' = Map((9, "e") -> 10),
    byJob' = Map({ id: 11, name: "f" } -> Red),
  }
  action keep = all {
    negative' = negative, largest' = largest, word' = word, flag' = flag, color' = color,
    job' = job, shapes' = shapes, empty' = empty, nested' = nested, pair' = pair,
    triple' = triple, some' = some, none' = none, byPair' = byPair, byJob' = byJob,
  }
  action step = any { keep }
}

module big {
  var n: int
  action init = n' = 2^70
  action step = n' = n
}

/// Types that the spec leaves to quint to infer.
module inferred {
  type Proc = str
  type Job = { id: int, name: str }
  var n: int
  action init = n' = 0
  action take(p: Proc): bool = all { p != "", n' = n }
  action submit(count, job) = all { job == { id: 1, name: "a" }, n' = n + count }
  action choose = {
    nondet q: Proc = Set("x").oneOf()
    nondet task = Set({ id: 1, name: "a" }).oneOf()
    nondet ok = Set(true).oneOf()
    all { q != "", task.id > 0, ok, n' = n }
  }
  action step = any {
    choose,
    { nondet p = Set("x").oneOf() take(p) },
    { nondet c = Set(1).oneOf() nondet j = Set({ id: 1, name: "a" }).oneOf() submit(c, j) },
  }
}
