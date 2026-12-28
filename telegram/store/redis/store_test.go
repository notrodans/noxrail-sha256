package redis_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	"github.com/notrodans/noxrail/telegram/bot/dialogue/storetest"
	store "github.com/notrodans/noxrail/telegram/store/redis"
	redis "github.com/redis/go-redis/v9"
)

func fixture(t *testing.T) *redis.Client {
	t.Helper()
	binary, err := exec.LookPath("redis-server")
	if err != nil {
		t.Skip("redis-server/Valkey unavailable")
	}
	dir, err := os.MkdirTemp("", "noxrail-redis-")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.RemoveAll(dir) })
	socket := filepath.Join(dir, "r.sock")
	cmd := exec.CommandContext(t.Context(), binary, "--port", "0", "--unixsocket", socket, "--unixsocketperm", "700", "--save", "", "--appendonly", "no", "--dir", dir, "--loglevel", "warning")
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = cmd.Process.Kill(); _ = cmd.Wait() })
	c := redis.NewClient(&redis.Options{Network: "unix", Addr: socket, MaxRetries: 0, DialTimeout: 100 * time.Millisecond})
	t.Cleanup(func() { _ = c.Close() })
	deadline := time.Now().Add(5 * time.Second)
	for time.Now().Before(deadline) {
		if err = c.Ping(t.Context()).Err(); err == nil {
			return c
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatalf("isolated Redis unavailable: %v", err)
	return nil
}

func TestContract(t *testing.T) {
	c := fixture(t)
	storetest.Run(t, func(t *testing.T) dialogue.Store {
		s, err := store.New(c, t.Name())
		if err != nil {
			t.Fatal(err)
		}
		return s
	})
}

func TestServerTTL(t *testing.T) {
	c := fixture(t)
	s, err := store.New(c, "ttl")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	key := dialogue.Key{BotID: 1, ChatID: 1, UserID: 1, Flow: "ttl"}
	r := dialogue.Record{Revision: dialogue.Revision{Session: "test", Version: 1}, ExpiresAt: now.Add(150 * time.Millisecond)}
	if ok, err := s.Create(t.Context(), key, r, now); err != nil || !ok {
		t.Fatal(ok, err)
	}
	deadline := time.Now().Add(3 * time.Second)
	for time.Now().Before(deadline) {
		n, err := c.Exists(t.Context(), "ttl:"+key.StorageKey()).Result()
		if err != nil {
			t.Fatal(err)
		}
		if n == 0 {
			return
		}
		time.Sleep(20 * time.Millisecond)
	}
	t.Fatal("Redis did not expire the record")
}

func TestCASAcrossIndependentClients(t *testing.T) {
	c1 := fixture(t)
	c2 := redis.NewClient(&redis.Options{Network: "unix", Addr: c1.Options().Addr, MaxRetries: -1})
	t.Cleanup(func() { _ = c2.Close() })
	s1, err := store.New(c1, "shared")
	if err != nil {
		t.Fatal(err)
	}
	s2, err := store.New(c2, "shared")
	if err != nil {
		t.Fatal(err)
	}
	key := dialogue.Key{BotID: 1, ChatID: 2, UserID: 3, Flow: "multi-instance"}
	now := time.Now()
	current := dialogue.Record{Revision: dialogue.Revision{Session: "shared", Version: 1}, ExpiresAt: now.Add(time.Minute)}
	if ok, err := s1.Create(t.Context(), key, current, now); err != nil || !ok {
		t.Fatal(ok, err)
	}
	next := current
	next.Revision.Version++
	var wins atomic.Int32
	var wg sync.WaitGroup
	for i := range 32 {
		s := s1
		if i%2 == 1 {
			s = s2
		}
		wg.Go(func() {
			applied, err := s.CompareAndSwap(t.Context(), key, current.Revision, &next, now)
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
	got, ok, err := s2.Load(t.Context(), key, now)
	if err != nil || !ok || got.Revision != next.Revision {
		t.Fatal(got, ok, err)
	}
}
