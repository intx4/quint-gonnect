module money {
  /// How the last request ended.
  type Outcome = Opened | Accepted | Rejected({ missing: int })
}
