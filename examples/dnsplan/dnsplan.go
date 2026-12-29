// Package dnsplan keeps the DNS record of an endpoint up to date with several
// independent enactors.
package dnsplan

import (
	"errors"
	"maps"
	"slices"
	"sync"
)

// Generation is the number of a plan. Zero means "no plan".
type Generation int

var (
	ErrStalePlan  = errors.New("plan is older than the one in use")
	ErrBusy       = errors.New("enactor already holds a plan")
	ErrNothingNew = errors.New("no plan newer than the one in use")
	ErrNoPlan     = errors.New("enactor holds no plan")
)

// Store keeps the published plans in memory and numbers them.
type Store struct {
	mu     sync.Mutex
	latest Generation
	plans  map[Generation]struct{}
}

func NewStore() *Store { return &Store{plans: map[Generation]struct{}{}} }

func (s *Store) Publish() Generation {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.latest++
	s.plans[s.latest] = struct{}{}
	return s.latest
}

func (s *Store) Latest() Generation {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.latest
}

func (s *Store) Plans() []Generation {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Sorted(maps.Keys(s.plans))
}

func (s *Store) DeleteOlderThan(g Generation) {
	s.mu.Lock()
	defer s.mu.Unlock()
	maps.DeleteFunc(s.plans, func(p Generation, _ struct{}) bool { return p < g })
}

// Endpoint serves one plan.
type Endpoint struct {
	mu     sync.Mutex
	active Generation
}

func (ep *Endpoint) Active() Generation {
	ep.mu.Lock()
	defer ep.mu.Unlock()
	return ep.active
}

// Write makes the endpoint serve g. The check that refuses a plan older than the
// one in use is left out, as in the outage; see step 5 of the README.
func (ep *Endpoint) Write(g Generation) error {
	ep.mu.Lock()
	defer ep.mu.Unlock()

	// Commented out to trigger a failure:
	//
	//  		 0. init()
	//           1. publish()
	//           2. pickUp(e: a)
	//           3. apply(e: a)
	//           4. publish()
	//           5. pickUp(e: b)
	//           6. publish()
	//           7. apply(e: b)
	//           8. applyRejected(e: a)
	//
	// if g < ep.active {
	// 	return ErrStalePlan
	// }

	ep.active = g
	return nil
}

// Enactor carries plans from the store to the endpoint. It has one owner and is
// not safe for concurrent use.
type Enactor struct {
	store    *Store
	endpoint *Endpoint
	held     Generation
}

func NewEnactor(s *Store, ep *Endpoint) *Enactor { return &Enactor{store: s, endpoint: ep} }

func (e *Enactor) Held() Generation { return e.held }

func (e *Enactor) PickUp() error {
	if e.held != 0 {
		return ErrBusy
	}
	latest := e.store.Latest()
	if latest <= e.endpoint.Active() {
		return ErrNothingNew
	}
	e.held = latest
	return nil
}

// Apply writes the held plan. A refused plan is given up.
func (e *Enactor) Apply() error {
	if e.held == 0 {
		return ErrNoPlan
	}
	err := e.endpoint.Write(e.held)
	if errors.Is(err, ErrStalePlan) {
		e.held = 0
	}
	return err
}

// CleanUp deletes the plans older than the held one.
func (e *Enactor) CleanUp() error {
	if e.held == 0 {
		return ErrNoPlan
	}
	e.store.DeleteOlderThan(e.held)
	e.held = 0
	return nil
}
