package webhook_test

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/notrodans/noxrail/telegram/bot/ingress"
	"github.com/notrodans/noxrail/telegram/bot/ingress/webhook"
)

func TestNativeWebhookAcknowledgesOutcome(t *testing.T) {
	bot, err := telego.NewBot("123456:" + strings.Repeat("x", 35))
	if err != nil {
		t.Fatal(err)
	}
	root := &telegohandler.HandlerGroup{}
	fail := errors.New("injected failure")
	seen := 0
	root.HandleMessage(func(_ *telegohandler.Context, m telego.Message) error {
		seen++
		if seen == 1 {
			return fail
		}
		return nil
	})
	reports := 0
	h, err := webhook.New(ingress.Native(bot, root), webhook.Options{Secret: "fixture", OnError: func(_ context.Context, id int, err error) {
		if id != 101 || !errors.Is(err, fail) {
			t.Errorf("report %d: %v", id, err)
		}
		reports++
	}})
	if err != nil {
		t.Fatal(err)
	}
	body := `{"update_id":101,"message":{"message_id":1,"date":1700000000,"chat":{"id":77,"type":"private"},"text":"hello"}}`
	for _, want := range []int{500, 200} {
		r := httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/telegram", strings.NewReader(body))
		r.Header.Set("X-Telegram-Bot-Api-Secret-Token", "fixture")
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("status=%d want=%d", w.Code, want)
		}
	}
	if seen != 2 || reports != 1 {
		t.Fatalf("seen=%d reports=%d", seen, reports)
	}
}

func TestWebhookRejectsInvalidRequests(t *testing.T) {
	handled := 0
	h, err := webhook.New(func(context.Context, telego.Update) error { handled++; return nil }, webhook.Options{Secret: "fixture", MaxBodyBytes: 64})
	if err != nil {
		t.Fatal(err)
	}
	for _, tt := range []struct {
		method, secret, body string
		status               int
	}{
		{"GET", "fixture", "{}", 405}, {"POST", "wrong", "{}", 401}, {"POST", "fixture", "{", 400}, {"POST", "fixture", "{}", 400}, {"POST", "fixture", strings.Repeat("x", 65), 413}, {"POST", "fixture", `{"update_id":2}`, 200},
	} {
		r := httptest.NewRequestWithContext(t.Context(), tt.method, "/", strings.NewReader(tt.body))
		r.Header.Set("X-Telegram-Bot-Api-Secret-Token", tt.secret)
		w := httptest.NewRecorder()
		h.ServeHTTP(w, r)
		if w.Code != tt.status {
			t.Fatalf("%+v got %d", tt, w.Code)
		}
	}
	if handled != 1 {
		t.Fatal(handled)
	}
}
