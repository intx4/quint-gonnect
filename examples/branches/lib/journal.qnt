module journal {
  type Entry = Deposit | Transfer | Audit

  var entries: List[Entry]

  action startJournal = entries' = []
  action record(e: Entry): bool = entries' = entries.append(e)

  /// Leaves a mark in the journal and touches no account.
  action audit = record(Audit)
}
