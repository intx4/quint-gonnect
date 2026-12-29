package dnsplan_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/dnsplan"
	"github.com/intx4/quint-gonnect/examples/dnsplan/dnsplanmbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec dnsplan.qnt

// TestDNSPlanDiverges passes if the replay of dnsplan fails as expected:
// Endpoint.Write accepts a stale plan. Go has no way to expect a failure, so the
// test runs itself in a child process, where it fails. To see that failure, run
//
//	SHOW_DIVERGENCE=1 go test -run TestDNSPlanDiverges
func TestDNSPlanDiverges(t *testing.T) {
	const env = "SHOW_DIVERGENCE"
	if os.Getenv(env) != "" {
		dnsplanmbttest.Run(t, func(*testing.T) dnsplanmbttest.Driver { return newDriver() }, gonnect.RunOptions{
			TraceDir: "dnsplanmbttest/testdata/dnsplan",
		})
		return
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestDNSPlanDiverges$")
	cmd.Env = append(os.Environ(), env+"=1")
	out, err := cmd.CombinedOutput()
	if _, failed := errors.AsType[*exec.ExitError](err); !failed {
		t.Fatalf("the replay of dnsplan must fail, got %v: if Endpoint.Write now refuses stale plans, "+
			"the bug that this example shows is gone\n%s", err, out)
	}
	for _, want := range []string{
		"--- FAIL: TestDNSPlanDiverges/saved_seed_0x3e4f6fd3_trace_5 ",
		`step 8, applyRejected: driver method failed: want "plan is older than the one in use", got <nil>`,
		"no new traces were generated",
	} {
		if !strings.Contains(string(out), want) {
			t.Errorf("the output lacks %q", want)
		}
	}
	if t.Failed() {
		t.Logf("output:\n%s", out)
	}
}

type driver struct {
	store    *dnsplan.Store
	endpoint *dnsplan.Endpoint
	enactors map[dnsplanmbttest.Enactor]*dnsplan.Enactor
}

func newDriver() *driver {
	store, endpoint := dnsplan.NewStore(), &dnsplan.Endpoint{}
	return &driver{
		store:    store,
		endpoint: endpoint,
		// The keys are the ENACTORS of the spec.
		enactors: map[dnsplanmbttest.Enactor]*dnsplan.Enactor{
			"a": dnsplan.NewEnactor(store, endpoint),
			"b": dnsplan.NewEnactor(store, endpoint),
		},
	}
}

// Init has nothing to do: a new driver is already in the initial state.
func (d *driver) Init(context.Context) error { return nil }

func (d *driver) Publish(context.Context) error {
	d.store.Publish()
	return nil
}

func (d *driver) PickUp(_ context.Context, e dnsplanmbttest.Enactor) error {
	return d.enactors[e].PickUp()
}

func (d *driver) Apply(_ context.Context, e dnsplanmbttest.Enactor) error {
	return d.enactors[e].Apply()
}

// ApplyRejected performs the same write as Apply, which the endpoint must refuse.
func (d *driver) ApplyRejected(_ context.Context, e dnsplanmbttest.Enactor) error {
	if err := d.enactors[e].Apply(); !errors.Is(err, dnsplan.ErrStalePlan) {
		return fmt.Errorf("want %q, got %v", dnsplan.ErrStalePlan, err)
	}
	return nil
}

func (d *driver) CleanUp(_ context.Context, e dnsplanmbttest.Enactor) error {
	return d.enactors[e].CleanUp()
}

// State reads every field from the system, not from the driver's own memory.
func (d *driver) State(context.Context) (dnsplanmbttest.State, error) {
	s := dnsplanmbttest.State{
		Latest: dnsplanmbttest.Generation(d.store.Latest()),
		Picked: map[dnsplanmbttest.Enactor]dnsplanmbttest.Generation{},
		Active: dnsplanmbttest.Generation(d.endpoint.Active()),
	}
	for _, p := range d.store.Plans() {
		s.Plans = append(s.Plans, dnsplanmbttest.Generation(p))
	}
	for name, e := range d.enactors {
		s.Picked[name] = dnsplanmbttest.Generation(e.Held())
	}
	return s, nil
}
