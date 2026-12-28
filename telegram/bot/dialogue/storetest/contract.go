// Package storetest runs the same behavioral contract against dialogue stores.
package storetest

import (
	"bytes"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
)

// Run verifies the shared store contract against fresh adapter instances.
func Run(t *testing.T, newStore func(*testing.T) dialogue.Store) {
	t.Helper()
	t.Run("lifecycle", func(t *testing.T) {
		s := newStore(t)
		ctx := t.Context()
		now := time.Now()
		key := dialogue.Key{BotID: 1, ChatID: 2, UserID: 3, Flow: "test"}
		r := dialogue.Record{Revision: dialogue.Revision{Session: "first", Version: 1}, ExpiresAt: now.Add(time.Minute), Payload: []byte("draft")}
		if ok, err := s.Create(ctx, key, r, now); err != nil || !ok {
			t.Fatal(ok, err)
		}
		if ok, err := s.Create(ctx, key, r, now); err != nil || ok {
			t.Fatal(ok, err)
		}
		got, ok, err := s.Load(ctx, key, now)
		if err != nil || !ok || got.Revision != r.Revision || !bytes.Equal(got.Payload, r.Payload) {
			t.Fatal(got, ok, err)
		}
		got.Payload[0] = 'X'
		got, ok, err = s.Load(ctx, key, now)
		if err != nil || !ok || string(got.Payload) != "draft" {
			t.Fatal(got, ok, err)
		}
		next := r
		next.Revision.Version = 2
		next.Payload = []byte("next")
		if ok, err := s.CompareAndSwap(ctx, key, r.Revision, &next, now); err != nil || !ok {
			t.Fatal(ok, err)
		}
		if ok, err := s.CompareAndSwap(ctx, key, r.Revision, &next, now); err != nil || ok {
			t.Fatal(ok, err)
		}
		if ok, err := s.CompareAndSwap(ctx, key, next.Revision, nil, now); err != nil || !ok {
			t.Fatal(ok, err)
		}
		if _, ok, err := s.Load(ctx, key, now); err != nil || ok {
			t.Fatal(ok, err)
		}
	})
	t.Run("expiry_no_ABA", func(t *testing.T) {
		s := newStore(t)
		ctx := t.Context()
		now := time.Now()
		key := dialogue.Key{BotID: 1, ChatID: -2, UserID: 3, TopicID: 6, Flow: "expiry"}
		old := dialogue.Record{Revision: dialogue.Revision{Session: "old", Version: 1}, ExpiresAt: now.Add(time.Minute), Payload: []byte("old")}
		if ok, err := s.Create(ctx, key, old, now); err != nil || !ok {
			t.Fatal(ok, err)
		}
		later := now.Add(2 * time.Minute)
		if _, ok, err := s.Load(ctx, key, later); err != nil || ok {
			t.Fatal(ok, err)
		}
		fresh := dialogue.Record{Revision: dialogue.Revision{Session: "fresh", Version: 1}, ExpiresAt: later.Add(time.Minute), Payload: []byte("fresh")}
		if ok, err := s.Create(ctx, key, fresh, later); err != nil || !ok {
			t.Fatal(ok, err)
		}
		stale := old
		stale.Revision.Version++
		stale.ExpiresAt = later.Add(time.Minute)
		if ok, err := s.CompareAndSwap(ctx, key, old.Revision, &stale, later); err != nil || ok {
			t.Fatal(ok, err)
		}
		got, ok, err := s.Load(ctx, key, later)
		if err != nil || !ok || got.Revision != fresh.Revision {
			t.Fatal(got, ok, err)
		}
	})
	t.Run("concurrent_CAS", func(t *testing.T) {
		s := newStore(t)
		ctx := t.Context()
		now := time.Now()
		key := dialogue.Key{BotID: 1, ChatID: 4, UserID: 3, Flow: "race"}
		r := dialogue.Record{Revision: dialogue.Revision{Session: "first", Version: 1}, ExpiresAt: now.Add(time.Minute)}
		if ok, err := s.Create(ctx, key, r, now); err != nil || !ok {
			t.Fatal(ok, err)
		}
		next := r
		next.Revision.Version++
		var wins atomic.Int32
		var wg sync.WaitGroup
		for i := 0; i < 32; i++ {
			wg.Go(func() {
				applied, err := s.CompareAndSwap(ctx, key, r.Revision, &next, now)
				if err != nil {
					t.Error(err)
				}
				if applied {
					wins.Add(1)
				}
			})
		}
		wg.Wait()
		if wins.Load() != 1 {
			t.Fatalf("wins=%d", wins.Load())
		}
	})
}
