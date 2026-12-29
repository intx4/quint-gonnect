/// A queue with one worker. It exists to push every Quint type through the
/// generated code: lists, sets, maps, tuples, records, sum types and options.
module jobqueue {
  type Option[a] = Some(a) | None
  type Job = { id: int, name: str }

  /// What the worker is doing.
  type Worker =
    | Idle
    | Running(Job)
    | Crashed({ job: Job, reason: str })

  var queue: List[Job]
  var worker: Worker
  /// Job id and whether it succeeded.
  var results: Set[(int, bool)]
  var attempts: str -> int
  var lastError: Option[str]

  action init = all {
    queue' = [],
    worker' = Idle,
    results' = Set(),
    attempts' = Map(),
    lastError' = None,
  }


  /// Add a job to the back of the queue.
  action submit = {
    nondet job = tuples(1.to(9), Set("mail", "report")).map(t => { id: t._1, name: t._2 }).oneOf()
    all {
      queue.length() < 3,
      queue' = queue.append(job),
      worker' = worker,
      results' = results,
      attempts' = attempts,
      lastError' = lastError,
    }
  }

  action start = all {
    queue.length() > 0,
    worker == Idle,
    worker' = Running(queue[0]),
    queue' = queue.tail(),
    attempts' = attempts.put(queue[0].name,
      1 + if (attempts.keys().contains(queue[0].name)) attempts.get(queue[0].name) else 0),
    results' = results,
    lastError' = lastError,
  }

  /// The running job ends. It gives a reason only when it fails.
  action finish = match worker {
    | Running(job) => {
        nondet ok = Set(true, false).oneOf()
        if (ok) all {
          worker' = Idle,
          results' = results.union(Set((job.id, true))),
          lastError' = None,
          queue' = queue,
          attempts' = attempts,
        } else {
          nondet reason = Set("timeout", "oom").oneOf()
          all {
            worker' = Crashed({ job: job, reason: reason }),
            results' = results.union(Set((job.id, false))),
            lastError' = Some(reason),
            queue' = queue,
            attempts' = attempts,
          }
        }
      }
    | _ => all { false, queue' = queue, worker' = worker, results' = results,
                 attempts' = attempts, lastError' = lastError }
  }

  action restart = all {
    match worker { | Crashed(_) => true | _ => false },
    worker' = Idle,
    queue' = queue,
    results' = results,
    attempts' = attempts,
    lastError' = lastError,
  }

  action step = any { submit, start, finish, restart }
}
