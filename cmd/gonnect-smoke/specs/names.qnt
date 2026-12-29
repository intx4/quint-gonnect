/// The names in traces of variables and actions of other modules.
module import_all {
  import plain.* from "./lib"
  action init = start
  action step = any { grow }
}

module import_as {
  import plain as p from "./lib"
  action init = p::start
  action step = any { p::grow }
}

module import_single {
  import plain.start from "./lib"
  import plain.grow from "./lib"
  action init = start
  action step = any { grow }
}

module instance_as {
  import limited(LIMIT = 5) as b from "./lib"
}

module instance_all {
  import limited(LIMIT = 5).* from "./lib"
}

module two_instances {
  import limited(LIMIT = 5) as a from "./lib"
  import limited(LIMIT = 6) as b from "./lib"
  action init = all { a::init, b::init }
  action a_fill = all { a::fill, b::n' = 0 }
  action b_fill = all { b::fill, a::n' = 0 }
  action step = any { a_fill, b_fill }
}

module inside_import {
  import middle.*
  action init = begin
  action step = any { both }
}

module inside_instance {
  import sized(SIZE = 1) as o
  action init = o::begin
  action step = any { o::both }
}

module middle {
  import limited(LIMIT = 3) as x from "./lib"
  var m: int
  action begin = all { x::init, m' = 0 }
  action both = all { x::fill, m' = 1 }
}

module sized {
  const SIZE: int
  import limited(LIMIT = 3) as x from "./lib"
  var m: int
  action begin = all { x::init, m' = 0 }
  action both = all { x::fill, m' = SIZE }
}
