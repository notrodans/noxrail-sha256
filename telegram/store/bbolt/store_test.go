package bbolt_test

import (
	"path/filepath"
	"testing"
	"time"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	"github.com/notrodans/noxrail/telegram/bot/dialogue/storetest"
	"github.com/notrodans/noxrail/telegram/store/bbolt"
	bolt "go.etcd.io/bbolt"
)

func TestContract(t *testing.T) {
	storetest.Run(t, func(t *testing.T) dialogue.Store {
		db, err := bolt.Open(filepath.Join(t.TempDir(), "state.bbolt"), 0600, nil)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { _ = db.Close() })
		store, err := bbolt.New(db, "dialogue")
		if err != nil {
			t.Fatal(err)
		}
		return store
	})
}
func TestReopen(t *testing.T) {
	file := filepath.Join(t.TempDir(), "state.bbolt")
	now := time.Now()
	db, err := bolt.Open(file, 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	s, err := bbolt.New(db, "dialogue")
	if err != nil {
		_ = db.Close()
		t.Fatal(err)
	}
	key := dialogue.Key{BotID: 1, ChatID: 2, UserID: 3, Flow: "lead"}
	r := dialogue.Record{Revision: dialogue.Revision{Session: "stable", Version: 1}, ExpiresAt: now.Add(time.Minute), Payload: []byte("draft")}
	if ok, err := s.Create(t.Context(), key, r, now); err != nil || !ok {
		_ = db.Close()
		t.Fatal(ok, err)
	}
	if err = db.Close(); err != nil {
		t.Fatal(err)
	}
	db, err = bolt.Open(file, 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	s, err = bbolt.New(db, "dialogue")
	if err != nil {
		t.Fatal(err)
	}
	got, ok, err := s.Load(t.Context(), key, now)
	if err != nil || !ok || got.Revision != r.Revision || string(got.Payload) != "draft" {
		t.Fatal(got, ok, err)
	}
}
