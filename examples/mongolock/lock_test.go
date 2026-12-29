package mongolock_test

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/modules/mongodb"
	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	mongooptions "go.mongodb.org/mongo-driver/v2/mongo/options"

	gonnect "github.com/intx4/quint-gonnect"
	"github.com/intx4/quint-gonnect/examples/mongolock"
	"github.com/intx4/quint-gonnect/examples/mongolock/mongolockmbttest"
)

//go:generate go run github.com/intx4/quint-gonnect/cmd/gonnect-gen -spec mongolock.qnt

// Both tests replay the trace that gonnect saved when it found the bug.
var options = gonnect.RunOptions{TraceDir: "mongolockmbttest/testdata/mongolock"}

func TestFixedLockRefinesSpec(t *testing.T) { replay(t, mongolock.NewLocker) }

// TestBuggyLockDiverges passes if the replay of the buggy lock fails as expected.
// Go has no way to expect a failure, so the test runs itself in a child process,
// where it fails. To see that failure, run
//
//	SHOW_DIVERGENCE=1 go test -run TestBuggyLockDiverges
func TestBuggyLockDiverges(t *testing.T) {
	const env = "SHOW_DIVERGENCE"
	if os.Getenv(env) != "" {
		replay(t, mongolock.NewBuggyLocker)
		return
	}
	cmd := exec.CommandContext(t.Context(), os.Args[0], "-test.run=^TestBuggyLockDiverges$")
	cmd.Env = append(os.Environ(), env+"=1")
	out, err := cmd.CombinedOutput()
	if _, failed := errors.AsType[*exec.ExitError](err); !failed {
		t.Fatalf("the replay of the buggy lock must fail, got %v\n%s", err, out)
	}
	for _, want := range []string{
		"--- FAIL: TestBuggyLockDiverges/saved_",
		"release: states diverge\n",
		"spec: NotFound\n",
		"impl: Released\n",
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

type newLocker func(context.Context, *mongo.Collection, func() time.Time) (*mongolock.Locker, error)

func replay(t *testing.T, newLocker newLocker) {
	db := startMongo(t)
	mongolockmbttest.Run(t, func(t *testing.T) mongolockmbttest.Driver { return newLockDriver(t, db, newLocker) }, options)
}

// ttl is TTL in mongolock.qnt. One unit of spec time is one second.
const ttl = 2 * time.Second

type lockDriver struct {
	coll       *mongo.Collection
	newLocker  newLocker
	locker     *mongolock.Locker
	now        int
	leases     map[owner]*mongolock.Lease
	lastResult mongolockmbttest.Result
}

type owner struct {
	proc mongolockmbttest.Proc
	key  mongolockmbttest.Key
}

func newLockDriver(t *testing.T, db *mongo.Database, newLocker newLocker) *lockDriver {
	d := &lockDriver{
		coll:      db.Collection(bson.NewObjectID().Hex()),
		newLocker: newLocker,
		leases:    map[owner]*mongolock.Lease{},
	}
	t.Cleanup(func() {
		if err := d.coll.Drop(context.Background()); err != nil {
			t.Errorf("drop collection: %v", err)
		}
	})
	return d
}

func (d *lockDriver) Init(ctx context.Context) (err error) {
	d.lastResult = mongolockmbttest.ResultNoResult
	d.locker, err = d.newLocker(ctx, d.coll, func() time.Time { return toTime(d.now) })
	return err
}

func (d *lockDriver) Acquire(ctx context.Context, p mongolockmbttest.Proc, k mongolockmbttest.Key) error {
	lease, err := d.locker.Acquire(ctx, string(k), ttl)
	switch {
	case errors.Is(err, mongolock.ErrBusy):
		d.lastResult = mongolockmbttest.ResultBusy
	case err != nil:
		return err
	default:
		d.lastResult = mongolockmbttest.ResultAcquired
		d.leases[owner{p, k}] = lease
	}
	return nil
}

func (d *lockDriver) Release(ctx context.Context, h mongolockmbttest.Handle) error {
	o := owner{h.Proc, h.Key}
	lease, ok := d.leases[o]
	if !ok {
		return fmt.Errorf("%s holds no lease on %s", h.Proc, h.Key)
	}
	err := lease.Release(ctx)
	switch {
	case errors.Is(err, mongolock.ErrNotFound):
		d.lastResult = mongolockmbttest.ResultNotFound
	case err != nil:
		return err
	default:
		d.lastResult = mongolockmbttest.ResultReleased
	}
	delete(d.leases, o)
	return nil
}

func (d *lockDriver) Tick(context.Context) error {
	d.now++
	d.lastResult = mongolockmbttest.ResultNoResult
	return nil
}

func (d *lockDriver) State(ctx context.Context) (mongolockmbttest.State, error) {
	s := mongolockmbttest.State{Now: d.now, Store: map[mongolockmbttest.Key]int{}, LastResult: d.lastResult}
	for o, lease := range d.leases {
		s.Handles = append(s.Handles, mongolockmbttest.Handle{Proc: o.proc, Key: o.key, ExpiresAt: toTick(lease.ExpiresAt)})
	}
	cur, err := d.coll.Find(ctx, bson.D{})
	if err != nil {
		return s, err
	}
	var docs []struct {
		Key       string    `bson:"key"`
		ExpiresAt time.Time `bson:"expires_at"`
	}
	if err := cur.All(ctx, &docs); err != nil {
		return s, err
	}
	for _, doc := range docs {
		s.Store[mongolockmbttest.Key(doc.Key)] = toTick(doc.ExpiresAt)
	}
	return s, nil
}

var epoch = time.Date(2030, 1, 1, 0, 0, 0, 0, time.UTC)

func toTime(tick int) time.Time { return epoch.Add(time.Duration(tick) * time.Second) }
func toTick(t time.Time) int    { return int(t.Sub(epoch) / time.Second) }

func startMongo(t *testing.T) *mongo.Database {
	container, err := mongodb.Run(t.Context(), "mongo:8")
	testcontainers.CleanupContainer(t, container)
	if err != nil {
		t.Fatalf("start MongoDB: %v", err)
	}
	uri, err := container.ConnectionString(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	client, err := mongo.Connect(mongooptions.Client().ApplyURI(uri))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := client.Disconnect(context.Background()); err != nil {
			t.Errorf("disconnect: %v", err)
		}
	})
	return client.Database("mongolock")
}
