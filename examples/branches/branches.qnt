/// Two branches of a bank. All of the state lives in imported modules: each
/// branch is an instance of `account`, and both write to one `journal`.
module branches {
  import account(LIMIT = 10) as north from "./lib/account"
  import account(LIMIT = 20) as south from "./lib/account"
  import journal.* from "./lib/journal"

  action init = all { north::open, south::open, startJournal }

  // Traces name an action without its instance, so each branch needs its own.

  /// Pays into the northern branch, which has the lower limit.
  action north_deposit(owner, amount) = all { north::deposit(owner, amount), south::keep, record(Deposit) }
  action south_deposit(owner, amount) = all { south::deposit(owner, amount), north::keep, record(Deposit) }

  action transfer = {
    nondet moved = 1.to(5).oneOf()
    all { north::withdraw(moved), south::receive(moved), record(Transfer) }
  }

  /// Leaves a mark in the journal and touches no account.
  action auditBranches = all { audit, north::keep, south::keep }

  action step = any {
    { nondet who = OWNERS.oneOf() nondet n = 1.to(8).oneOf() north_deposit(who, n) },
    { nondet who = OWNERS.oneOf() nondet n = 1.to(8).oneOf() south_deposit(who, n) },
    transfer,
    auditBranches,
  }

  pure val OWNERS = Set("ann", "bob")
}
