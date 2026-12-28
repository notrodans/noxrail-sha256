// Package memory provides an in-process dialogue store for tests and ephemeral bots.
package memory

import (
	"context"
	"slices"
	"sync"
	"time"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
)

// Store keeps isolated, ephemeral records in memory.
type Store struct {
	mu      sync.Mutex
	records map[dialogue.Key]dialogue.Record
}

// New creates an in-memory dialogue store.
func New() *Store { return &Store{records: make(map[dialogue.Key]dialogue.Record)} }

var _ dialogue.Store = (*Store)(nil)

func clone(r dialogue.Record) dialogue.Record { r.Payload = slices.Clone(r.Payload); return r }

func (s *Store) Load(ctx context.Context, key dialogue.Key, now time.Time) (dialogue.Record, bool, error) {
	if err := key.Validate(); err != nil {
		return dialogue.Record{}, false, err
	}
	if err := ctx.Err(); err != nil {
		return dialogue.Record{}, false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return dialogue.Record{}, false, err
	}
	r, ok := s.records[key]
	if !ok || !r.Live(now) {
		delete(s.records, key)
		return dialogue.Record{}, false, nil
	}
	return clone(r), true, nil
}

func (s *Store) Create(ctx context.Context, key dialogue.Key, r dialogue.Record, now time.Time) (bool, error) {
	if err := dialogue.ValidateWrite(key, r, now); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	if s.records == nil {
		s.records = make(map[dialogue.Key]dialogue.Record)
	}
	if old, ok := s.records[key]; ok && old.Live(now) {
		return false, nil
	}
	s.records[key] = clone(r)
	return true, nil
}

func (s *Store) CompareAndSwap(ctx context.Context, key dialogue.Key, expected dialogue.Revision, next *dialogue.Record, now time.Time) (bool, error) {
	if err := dialogue.ValidateReplacement(key, expected, next, now); err != nil {
		return false, err
	}
	if err := ctx.Err(); err != nil {
		return false, err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return false, err
	}
	old, ok := s.records[key]
	if !ok || !old.Live(now) {
		delete(s.records, key)
		return false, nil
	}
	if old.Revision != expected {
		return false, nil
	}
	if next == nil {
		delete(s.records, key)
	} else {
		s.records[key] = clone(*next)
	}
	return true, nil
}

// PurgeExpired deletes expired records. Call from application housekeeping;
// no background goroutine or scheduler is started by the store.
func (s *Store) PurgeExpired(ctx context.Context, now time.Time) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	n := 0
	for key, r := range s.records {
		if err := ctx.Err(); err != nil {
			return n, err
		}
		if !r.Live(now) {
			delete(s.records, key)
			n++
		}
	}
	return n, nil
}
