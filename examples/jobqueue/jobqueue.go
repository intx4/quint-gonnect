// Package jobqueue is an in-memory job queue with a single worker.
package jobqueue

import "errors"

const capacity = 3

var ErrFull = errors.New("queue is full")

type Job struct {
	ID   int
	Name string
}

type Result struct {
	JobID int
	OK    bool
}

type Queue struct {
	pending  []Job
	running  *Job
	crash    *Crash
	results  []Result
	attempts map[string]int
}

// Crash says why the worker stopped.
type Crash struct {
	Job    Job
	Reason string
}

func New() *Queue { return &Queue{attempts: map[string]int{}} }

func (q *Queue) Submit(j Job) error {
	if len(q.pending) == capacity {
		return ErrFull
	}
	q.pending = append(q.pending, j)
	return nil
}

// Start hands the oldest job to the worker. It reports false if there is no job
// or the worker is not free.
func (q *Queue) Start() bool {
	if len(q.pending) == 0 || q.running != nil || q.crash != nil {
		return false
	}
	job := q.pending[0]
	q.pending = q.pending[1:]
	q.running = &job
	q.attempts[job.Name]++
	return true
}

func (q *Queue) Succeed() {
	q.results = append(q.results, Result{q.running.ID, true})
	q.running = nil
}

func (q *Queue) Fail(reason string) {
	q.results = append(q.results, Result{q.running.ID, false})
	q.crash = &Crash{*q.running, reason}
	q.running = nil
}

func (q *Queue) Restart() { q.crash = nil }

func (q *Queue) Pending() []Job           { return q.pending }
func (q *Queue) Running() *Job            { return q.running }
func (q *Queue) Crashed() *Crash          { return q.crash }
func (q *Queue) Results() []Result        { return q.results }
func (q *Queue) Attempts() map[string]int { return q.attempts }
