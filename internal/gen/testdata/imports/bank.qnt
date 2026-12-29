module bank {
  const LIMIT: int

  type Owner = str

  var balance: int

  action init = balance' = 0
  action deposit(owner: Owner, amount: int): bool = all { owner != "", balance + amount <= LIMIT, balance' = balance + amount }
  action spend = { nondet cost = Set(1, 2).oneOf() balance' = balance - cost }
  action step = any { spend, { nondet who = Set("ann").oneOf() nondet n = Set(1).oneOf() deposit(who, n) } }
  action withPick(f: int => bool): bool = { nondet k = Set(1, 2).oneOf() all { f(k), balance' = k } }
}
