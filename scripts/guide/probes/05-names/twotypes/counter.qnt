module counter {
  type Foo_Bar = int
  type FooBar = str
  type Foo_bar = bool
  type Foo__Bar = int
  var a: Foo_Bar
  var b: FooBar
  var c: Foo_bar
  var d: Foo__Bar
  action init = all { a' = 0, b' = "", c' = true, d' = 1 }
  action add = all { a' = a, b' = b, c' = c, d' = d }
  action step = any { add }
}
