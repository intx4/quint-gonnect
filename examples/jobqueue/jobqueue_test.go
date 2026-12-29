package jobqueue_test

import (
	"context"
	"errors"
	"slices"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/jobqueue"
	"github.com/intx4/quint-gonnect/examples/jobqueue/jobqueuembttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec jobqueue.qnt

func TestJobQueue(t *testing.T) {
	jobqueuembttest.Run(t, func(*testing.T) jobqueuembttest.Driver { return &driver{q: jobqueue.New()} }, gonnect.RunOptions{})
}

type driver struct {
	q         *jobqueue.Queue
	lastError *string
}

// Init has nothing to do: a new queue is already in the initial state.
func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Submit(_ context.Context, job jobqueuembttest.Job) error {
	return d.q.Submit(jobqueue.Job{ID: job.Id, Name: job.Name})
}

func (d *driver) Start(context.Context) error {
	if !d.q.Start() {
		return errors.New("no job was started")
	}
	return nil
}

func (d *driver) Finish(_ context.Context, ok bool, reason *string) error {
	if ok {
		d.q.Succeed()
	} else {
		d.q.Fail(*reason)
	}
	d.lastError = reason
	return nil
}

func (d *driver) Restart(context.Context) error {
	d.q.Restart()
	return nil
}

func (d *driver) State(context.Context) (jobqueuembttest.State, error) {
	s := jobqueuembttest.State{Worker: jobqueuembttest.WorkerIdle{}, Attempts: d.q.Attempts(), LastError: d.lastError}
	for _, j := range d.q.Pending() {
		s.Queue = append(s.Queue, specJob(j))
	}
	if j := d.q.Running(); j != nil {
		s.Worker = jobqueuembttest.WorkerRunning{Value: specJob(*j)}
	}
	if c := d.q.Crashed(); c != nil {
		s.Worker = jobqueuembttest.WorkerCrashed{Job: specJob(c.Job), Reason: c.Reason}
	}
	// The queue logs every result and the spec keeps a set, so repeats are left out.
	for _, r := range d.q.Results() {
		result := gonnect.Tuple2[int, bool]{V1: r.JobID, V2: r.OK}
		if !slices.Contains(s.Results, result) {
			s.Results = append(s.Results, result)
		}
	}
	return s, nil
}

func specJob(j jobqueue.Job) jobqueuembttest.Job { return jobqueuembttest.Job{Id: j.ID, Name: j.Name} }
