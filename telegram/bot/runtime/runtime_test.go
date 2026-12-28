package runtime_test

import (
	"context"
	"io"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/notrodans/noxrail/telegram/bot/ingress/webhook"
	botruntime "github.com/notrodans/noxrail/telegram/bot/runtime"
)

func TestWebhookLifecycle(t *testing.T) {
	bot, err := telego.NewBot("123456:" + strings.Repeat("x", 35))
	if err != nil {
		t.Fatal(err)
	}
	root := &telegohandler.HandlerGroup{}
	var received atomic.Int32
	root.Handle(func(_ *telegohandler.Context, _ telego.Update) error { received.Add(1); return nil })
	var listenConfig net.ListenConfig
	listener, err := listenConfig.Listen(t.Context(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := listener.Addr().String()
	_ = listener.Close()
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	done := make(chan error, 1)
	go func() {
		done <- botruntime.Run(ctx, bot, root, botruntime.Options{Mode: botruntime.Webhook, Listen: addr, Path: "/telegram/", Webhook: webhook.Options{Secret: "fixture"}})
	}()
	client := &http.Client{Timeout: 500 * time.Millisecond}
	defer client.CloseIdleConnections()
	until := time.Now().Add(5 * time.Second)
	ready := false
	for time.Now().Before(until) {
		req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+"/telegram/", strings.NewReader(`{"update_id":1}`))
		if err != nil {
			t.Fatal(err)
		}
		req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "fixture")
		res, err := client.Do(req)
		if err != nil {
			time.Sleep(10 * time.Millisecond)
			continue
		}
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()
		if res.StatusCode != 200 {
			t.Fatalf("status=%d", res.StatusCode)
		}
		ready = true
		break
	}
	if !ready {
		t.Fatal("webhook did not become ready")
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, "http://"+addr+"/telegram/unexpected", strings.NewReader(`{"update_id":2}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("X-Telegram-Bot-Api-Secret-Token", "fixture")
	res, err := client.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	_ = res.Body.Close()
	if res.StatusCode != http.StatusNotFound {
		t.Errorf("unexpected path accepted: %d", res.StatusCode)
	}
	if received.Load() != 1 {
		t.Errorf("dispatch count=%d", received.Load())
	}
	cancel()
	select {
	case err := <-done:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("runtime did not shut down")
	}
}

func TestInvalidWebhookPathReturnsError(t *testing.T) {
	bot, err := telego.NewBot("123456:" + strings.Repeat("x", 35))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithCancel(t.Context())
	cancel()
	err = botruntime.Run(ctx, bot, &telegohandler.HandlerGroup{}, botruntime.Options{Mode: botruntime.Webhook, Path: "/%zz", Webhook: webhook.Options{Secret: "fixture"}})
	if err == nil {
		t.Fatal("invalid path accepted")
	}
}
