/// Every way we know of in which an action can get its name and picks.
module tricky {
  type Msg = Ping(int) | Nil
  type Option[a] = Some(a) | None

  var n: int
  var last: Option[int]

  action keep = last' = last
  action assignN(x: int): bool = all { n' = x, keep }
  action one = assignN(1)
  action two = { nondet a = Set(1, 2).oneOf() assignN(a) }

  /// The inner `any` renames the step, but the pick made before it stays.
  action pickThenAny = { nondet q = Set(7, 8).oneOf() any { one, two } }

  /// One of the two branches makes no pick.
  action sometimesPicks =
    if (n > 5) all { n' = 0, keep }
    else { nondet r = Set("x", "y").oneOf() all { r != "", n' = 9, keep } }

  /// A pick that is itself an Option, not to be confused with an optional pick.
  action pickOption = { nondet o = Set(None, Some(4)).oneOf() all { n' = 3, last' = o } }

  /// Arguments are evaluated first, so these are steps `one` and `assignN`.
  action wrap(act: bool): bool = act
  action callWith(f: int => bool): bool = f(2)

  action viaLambda = callWith(x => { nondet y = Set((x, true)).oneOf() all { n' = y._1, keep } })

  action init = all { n' = 0, last' = None }

  action step = any {
    pickThenAny,
    sometimesPicks,
    pickOption,
    wrap(one),
    callWith(assignN),
    wrap({ nondet j = Set(1, 2).oneOf() all { n' = j, last' = last } }),
    viaLambda,
    all { n >= 0, two },
    { nondet m = Set(Ping(5), Nil).oneOf() match m { | Ping(i) => assignN(i) | Nil => one } },
  }
}
