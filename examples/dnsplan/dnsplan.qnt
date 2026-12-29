// -*- mode: Bluespec; -*-

/// A toy model of how a DNS record is kept up to date by several workers, after
/// the outage of October 2025 in which a regional endpoint lost its DNS record.
///
/// A planner publishes plans, each newer than the last. Enactors work on their
/// own: each picks up the latest plan, writes it to the endpoint some time
/// later, and then deletes the plans that are older than the one in use.
///
/// The danger is a slow enactor. By the time it writes, another enactor may have
/// written a newer plan. If the old write goes through, the endpoint points at an
/// old plan, and the clean-up of the faster enactor then deletes that plan, which
/// leaves the endpoint with no record at all.
///
/// This spec describes the system that is safe: the endpoint accepts a write only
/// if its plan is newer than the plan in use. The number of the plan acts as a
/// fencing token, checked at the moment of the write.
module dnsplan {
  type Enactor = str
  /// The number of a plan. Plans are numbered 1, 2, 3, ...; 0 means "no plan".
  type Generation = int

  pure val ENACTORS = Set("a", "b")
  pure val MAX_PLANS = 3

  /// The number of the newest plan that the planner has published.
  var latest: Generation
  /// The plans that are stored and have not been cleaned up.
  var plans: Set[Generation]
  /// The plan that each enactor is holding, 0 if it holds none.
  var picked: Enactor -> Generation
  /// The plan that the endpoint serves, 0 while it has no record.
  var active: Generation

  action init = all {
    latest' = 0,
    plans' = Set(),
    picked' = ENACTORS.mapBy(_ => 0),
    active' = 0,
  }

  /// The planner publishes a new plan.
  action publish = all {
    latest < MAX_PLANS,
    latest' = latest + 1,
    plans' = plans.union(Set(latest + 1)),
    picked' = picked,
    active' = active,
  }

  /// An idle enactor takes the newest plan, if the endpoint does not serve it
  /// already. It does not write the plan yet.
  action pickUp(e: Enactor): bool = all {
    picked.get(e) == 0,
    latest > active,
    picked' = picked.set(e, latest),
    latest' = latest,
    plans' = plans,
    active' = active,
  }

  /// An enactor writes its plan to the endpoint, and the endpoint accepts it,
  /// because the plan is newer than the one in use.
  action apply(e: Enactor): bool = all {
    picked.get(e) > active,
    active' = picked.get(e),
    latest' = latest,
    plans' = plans,
    picked' = picked,
  }

  /// An enactor writes a plan that is older than the one in use, and the endpoint
  /// refuses the write. Nothing changes, and the enactor gives the plan up.
  action applyRejected(e: Enactor): bool = all {
    picked.get(e) > 0,
    picked.get(e) < active,
    picked' = picked.set(e, 0),
    latest' = latest,
    plans' = plans,
    active' = active,
  }

  /// An enactor whose plan is in use deletes the plans that are older than it,
  /// and becomes idle.
  action cleanUp(e: Enactor): bool = all {
    picked.get(e) > 0,
    picked.get(e) == active,
    plans' = plans.filter(p => p >= active),
    picked' = picked.set(e, 0),
    latest' = latest,
    active' = active,
  }

  action step = any {
    publish,
    {
      nondet e = ENACTORS.oneOf()
      any { pickUp(e), apply(e), applyRejected(e), cleanUp(e) }
    },
  }

  /// The endpoint never points at a plan that has been deleted. In the outage
  /// this is what broke: the record of the endpoint became empty.
  invariant endpointResolves = active == 0 or plans.contains(active)

  /// The endpoint never serves a plan that does not exist yet.
  invariant noPlanFromTheFuture = active <= latest

  /// The race is armed: one enactor still holds a plan that is older than the one
  /// in use, while another enactor, whose plan is in use, has yet to clean up.
  observation raceArmed = and {
    ENACTORS.exists(slow => picked.get(slow) > 0 and picked.get(slow) < active),
    ENACTORS.exists(fast => picked.get(fast) == active),
  }
}
