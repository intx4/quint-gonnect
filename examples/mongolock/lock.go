// Package mongolock is a lease lock on MongoDB with one document per key.
package mongolock

import (
	"context"
	"errors"
	"fmt"
	"time"

	"go.mongodb.org/mongo-driver/v2/bson"
	"go.mongodb.org/mongo-driver/v2/mongo"
	"go.mongodb.org/mongo-driver/v2/mongo/options"
)

var (
	ErrBusy     = errors.New("lock is busy")
	ErrNotFound = errors.New("lock not found")
)

// Locker hands out leases. An expired lease stays in the collection until the
// next Acquire takes it over.
type Locker struct {
	coll       *mongo.Collection
	now        func() time.Time
	checkOwner bool
}

// NewLocker returns a Locker whose leases release only their own lock.
func NewLocker(ctx context.Context, coll *mongo.Collection, now func() time.Time) (*Locker, error) {
	l, err := NewBuggyLocker(ctx, coll, now)
	if err != nil {
		return nil, err
	}
	l.checkOwner = true
	return l, nil
}

// NewBuggyLocker returns a Locker with a bug, for the test that shows how gonnect
// finds it: Release does not check the owner, so an expired lease deletes the lock
// of whoever took it over.
func NewBuggyLocker(ctx context.Context, coll *mongo.Collection, now func() time.Time) (*Locker, error) {
	_, err := coll.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "key", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		return nil, fmt.Errorf("create key index: %w", err)
	}
	return &Locker{coll: coll, now: now}, nil
}

// Lease is a successful Acquire.
type Lease struct {
	Key       string
	ExpiresAt time.Time
	coll      *mongo.Collection
	document  bson.D // the filter that Release deletes by
}

// Acquire returns ErrBusy while another lease on key is live.
func (l *Locker) Acquire(ctx context.Context, key string, ttl time.Duration) (*Lease, error) {
	now := l.now()
	expiresAt := now.Add(ttl)
	document := bson.D{{Key: "key", Value: key}}
	set := bson.D{{Key: "expires_at", Value: expiresAt}}
	if l.checkOwner {
		owner := bson.E{Key: "owner", Value: bson.NewObjectID()}
		document = append(document, owner)
		set = append(set, owner)
	}
	// A live document does not match the filter, so the upsert tries to insert
	// a second one and hits the unique index.
	_, err := l.coll.UpdateOne(ctx,
		bson.D{{Key: "key", Value: key}, {Key: "expires_at", Value: bson.D{{Key: "$lte", Value: now}}}},
		bson.D{{Key: "$set", Value: set}},
		options.UpdateOne().SetUpsert(true),
	)
	if mongo.IsDuplicateKeyError(err) {
		return nil, ErrBusy
	}
	if err != nil {
		return nil, fmt.Errorf("acquire %q: %w", key, err)
	}
	return &Lease{Key: key, ExpiresAt: expiresAt, coll: l.coll, document: document}, nil
}

// Release deletes the lock. It returns ErrNotFound if the lock is gone, or, unless
// the Locker is a buggy one, if it belongs to a later lease.
func (l *Lease) Release(ctx context.Context) error {
	res, err := l.coll.DeleteOne(ctx, l.document)
	if err != nil {
		return fmt.Errorf("release %q: %w", l.Key, err)
	}
	if res.DeletedCount == 0 {
		return ErrNotFound
	}
	return nil
}
