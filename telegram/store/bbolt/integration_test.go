package bbolt_test

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/notrodans/noxrail/telegram/bot/callback"
	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	"github.com/notrodans/noxrail/telegram/bot/ingress"
	"github.com/notrodans/noxrail/telegram/bot/ingress/webhook"
	"github.com/notrodans/noxrail/telegram/store/bbolt"
	bolt "go.etcd.io/bbolt"
)

type failureStore struct {
	dialogue.Store
	fail atomic.Bool
}

var errInjected = errors.New("injected write failure")

func (s *failureStore) CompareAndSwap(ctx context.Context, key dialogue.Key, revision dialogue.Revision, next *dialogue.Record, now time.Time) (bool, error) {
	if s.fail.CompareAndSwap(true, false) {
		return false, errInjected
	}
	return s.Store.CompareAndSwap(ctx, key, revision, next, now)
}
func TestNativeWebhookDialogueRetry(t *testing.T) {
	db, err := bolt.Open(filepath.Join(t.TempDir(), "state.bbolt"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	base, err := bbolt.New(db, "dialogue")
	if err != nil {
		t.Fatal(err)
	}
	s := &failureStore{Store: base}
	s.fail.Store(true)
	engine, err := dialogue.New[string, string](s, time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	key := dialogue.Key{BotID: 1, ChatID: 2, UserID: 3, Flow: "fixture"}
	bot, err := telego.NewBot("123456:" + strings.Repeat("x", 35))
	if err != nil {
		t.Fatal(err)
	}
	root := &telegohandler.HandlerGroup{}
	codec, err := callback.Int("begin")
	if err != nil {
		t.Fatal(err)
	}
	root.HandleCallbackQuery(codec.Handler(func(ctx *telegohandler.Context, q telego.CallbackQuery, v int) error {
		_, _, err := engine.Start(ctx, key, "name", "")
		return err
	}, nil), codec.Predicate())
	root.HandleMessage(func(ctx *telegohandler.Context, m telego.Message) error {
		session, ok, err := engine.Load(ctx, key)
		if err != nil || !ok {
			return err
		}
		if session.Step != "name" {
			return nil
		}
		_, _, err = engine.Transition(ctx, key, session.Revision, "done", m.Text)
		return err
	})
	h, err := webhook.New(ingress.Native(bot, root), webhook.Options{Secret: "fixture", OnError: func(context.Context, int, error) {}})
	if err != nil {
		t.Fatal(err)
	}
	post := func(body string, want int) {
		req := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/telegram", strings.NewReader(body))
		req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "fixture")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, req)
		if w.Code != want {
			t.Fatalf("status=%d want=%d", w.Code, want)
		}
	}
	data, err := codec.Encode(1)
	if err != nil {
		t.Fatal(err)
	}
	post(fmt.Sprintf(`{"update_id":100,"callback_query":{"id":"fixture","from":{"id":3,"is_bot":false,"first_name":"Alice"},"chat_instance":"test","data":%q}}`, data), 200)
	message := `{"update_id":101,"message":{"message_id":1,"date":1700000000,"chat":{"id":2,"type":"private"},"text":"Alice"}}`
	post(message, 500)
	after, ok, err := engine.Load(t.Context(), key)
	if err != nil || !ok || after.Step != "name" {
		t.Fatal(after, ok, err)
	}
	post(message, 200)
	post(message, 200)
	after, ok, err = engine.Load(t.Context(), key)
	if err != nil || !ok || after.Step != "done" || after.Data != "Alice" || after.Revision.Version != 2 {
		t.Fatal(after, ok, err)
	}
}

func TestPurge(t *testing.T) {
	db, err := bolt.Open(filepath.Join(t.TempDir(), "state.bbolt"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	s, err := bbolt.New(db, "dialogue")
	if err != nil {
		t.Fatal(err)
	}
	now := time.Now()
	for i := 1; i <= 4; i++ {
		key := dialogue.Key{BotID: 1, ChatID: 2, UserID: int64(i), Flow: "test"}
		r := dialogue.Record{Revision: dialogue.Revision{Session: fmt.Sprint(i), Version: 1}, ExpiresAt: now.Add(time.Minute)}
		if i == 4 {
			r.ExpiresAt = now.Add(3 * time.Minute)
		}
		if ok, err := s.Create(t.Context(), key, r, now); err != nil || !ok {
			t.Fatal(ok, err)
		}
	}
	n, err := s.PurgeExpired(t.Context(), now.Add(2*time.Minute))
	if err != nil || n != 3 {
		t.Fatalf("purged=%d err=%v", n, err)
	}
	if err = db.View(func(tx *bolt.Tx) error {
		if got := tx.Bucket([]byte("dialogue")).Stats().KeyN; got != 1 {
			return fmt.Errorf("keys=%d", got)
		}
		return nil
	}); err != nil {
		t.Fatal(err)
	}
}

// A successful database COMMIT can precede a lost HTTP acknowledgment. The
// application owns the durable source ID, not the Telegram router.
func TestLostAcknowledgmentAfterCommit(t *testing.T) {
	db, err := bolt.Open(filepath.Join(t.TempDir(), "app.bbolt"), 0600, nil)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if err := db.Close(); err != nil {
			t.Error(err)
		}
	})
	if err = db.Update(func(tx *bolt.Tx) error { _, err := tx.CreateBucket([]byte("leads")); return err }); err != nil {
		t.Fatal(err)
	}
	bot, err := telego.NewBot("123456:" + strings.Repeat("x", 35))
	if err != nil {
		t.Fatal(err)
	}
	root := &telegohandler.HandlerGroup{}
	var calls atomic.Int32
	root.HandleMessage(func(c *telegohandler.Context, m telego.Message) error {
		calls.Add(1)
		// Fixture's application operation: the unique key is scoped to the bot.
		source := []byte(fmt.Sprintf("fixture-bot:%d", c.UpdateID()))
		return db.Update(func(tx *bolt.Tx) error {
			b := tx.Bucket([]byte("leads"))
			if b.Get(source) != nil {
				return nil
			}
			return b.Put(source, []byte(m.Text))
		})
	})
	h, err := webhook.New(ingress.Native(bot, root), webhook.Options{Secret: "fixture"})
	if err != nil {
		t.Fatal(err)
	}
	var first atomic.Bool
	first.Store(true)
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if first.CompareAndSwap(true, false) {
			// Execute the complete native handler and commit, then deliberately drop
			// the connection before forwarding its HTTP success to the sender.
			recorded := httptest.NewRecorder()
			h.ServeHTTP(recorded, r)
			if recorded.Code != http.StatusOK {
				t.Errorf("first dispatch status=%d", recorded.Code)
			}
			conn, _, e := w.(http.Hijacker).Hijack()
			if e != nil {
				t.Error(e)
				return
			}
			_ = conn.Close()
			return
		}
		h.ServeHTTP(w, r)
	}))
	defer server.Close()
	post := func() (int, error) {
		req, err := http.NewRequestWithContext(t.Context(), http.MethodPost, server.URL, strings.NewReader(`{"update_id":301,"message":{"message_id":1,"date":1700000000,"chat":{"id":2,"type":"private"},"text":"Alice"}}`))
		if err != nil {
			return 0, err
		}
		req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "fixture")
		res, err := server.Client().Do(req)
		if err != nil {
			return 0, err
		}
		_, readErr := io.Copy(io.Discard, res.Body)
		return res.StatusCode, errors.Join(readErr, res.Body.Close())
	}
	if status, err := post(); err == nil {
		t.Fatalf("HTTP acknowledgment unexpectedly delivered: %d", status)
	}
	assertOne := func() {
		t.Helper()
		if err := db.View(func(tx *bolt.Tx) error {
			b := tx.Bucket([]byte("leads"))
			if b.Stats().KeyN != 1 || string(b.Get([]byte("fixture-bot:301"))) != "Alice" {
				return errors.New("expected exactly one committed lead")
			}
			return nil
		}); err != nil {
			t.Fatal(err)
		}
	}
	assertOne()
	for i := 0; i < 2; i++ {
		if status, err := post(); err != nil || status != http.StatusOK {
			t.Fatal(status, err)
		}
	}
	assertOne()
	if calls.Load() != 3 {
		t.Fatalf("dispatch calls=%d", calls.Load())
	}
}
