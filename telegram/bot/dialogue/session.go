package dialogue

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"time"
)

// Session contains application-defined step and draft data. This is presentation
// state, not the authoritative record of a commercial operation.
type Session[Step comparable, Data any] struct {
	Step      Step
	Data      Data
	Revision  Revision
	ExpiresAt time.Time
}

type payload[Step comparable, Data any] struct {
	Step Step `json:"step"`
	Data Data `json:"data"`
}

// Engine manages typed sessions using a caller-owned Store and inactivity TTL.
type Engine[Step comparable, Data any] struct {
	store Store
	ttl   time.Duration
	now   func() time.Time
}

// New creates an engine with a positive session inactivity TTL.
func New[Step comparable, Data any](store Store, ttl time.Duration) (*Engine[Step, Data], error) {
	if store == nil || ttl <= 0 {
		return nil, errors.New("dialogue: store and positive TTL required")
	}
	return &Engine[Step, Data]{store: store, ttl: ttl, now: time.Now}, nil
}

// Start creates a new live session only when the key is absent or expired.
func (e *Engine[S, D]) Start(ctx context.Context, key Key, step S, data D) (Session[S, D], bool, error) {
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return Session[S, D]{}, false, err
	}
	now := e.now()
	session := Session[S, D]{Step: step, Data: data, Revision: Revision{Session: hex.EncodeToString(id[:]), Version: 1}, ExpiresAt: now.Add(e.ttl)}
	record, err := e.record(session)
	if err != nil {
		return Session[S, D]{}, false, err
	}
	ok, err := e.store.Create(ctx, key, record, now)
	if err != nil || !ok {
		return Session[S, D]{}, ok, err
	}
	return session, true, nil
}

// Load returns the current live session, if any.
func (e *Engine[S, D]) Load(ctx context.Context, key Key) (Session[S, D], bool, error) {
	r, ok, err := e.store.Load(ctx, key, e.now())
	if err != nil || !ok {
		return Session[S, D]{}, ok, err
	}
	var v payload[S, D]
	if err = json.Unmarshal(r.Payload, &v); err != nil {
		return Session[S, D]{}, false, err
	}
	return Session[S, D]{Step: v.Step, Data: v.Data, Revision: r.Revision, ExpiresAt: r.ExpiresAt}, true, nil
}

// Transition atomically advances a previously observed revision and refreshes
// the inactivity TTL. A conflict is returned as applied=false; no hidden retry.
func (e *Engine[S, D]) Transition(ctx context.Context, key Key, expected Revision, step S, data D) (Session[S, D], bool, error) {
	if expected.Version == ^uint64(0) {
		return Session[S, D]{}, false, errors.New("dialogue: revision exhausted")
	}
	now := e.now()
	session := Session[S, D]{Step: step, Data: data, Revision: Revision{Session: expected.Session, Version: expected.Version + 1}, ExpiresAt: now.Add(e.ttl)}
	record, err := e.record(session)
	if err != nil {
		return Session[S, D]{}, false, err
	}
	applied, err := e.store.CompareAndSwap(ctx, key, expected, &record, now)
	if err != nil || !applied {
		return Session[S, D]{}, applied, err
	}
	return session, true, nil
}

// Finish removes the session only when its observed revision is still current.
func (e *Engine[S, D]) Finish(ctx context.Context, key Key, expected Revision) (bool, error) {
	return e.store.CompareAndSwap(ctx, key, expected, nil, e.now())
}

func (e *Engine[S, D]) record(s Session[S, D]) (Record, error) {
	b, err := json.Marshal(payload[S, D]{Step: s.Step, Data: s.Data})
	if err != nil {
		return Record{}, err
	}
	return Record{Revision: s.Revision, ExpiresAt: s.ExpiresAt, Payload: b}, nil
}
