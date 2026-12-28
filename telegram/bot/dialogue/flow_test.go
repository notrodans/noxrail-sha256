package dialogue_test

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	"github.com/notrodans/noxrail/telegram/bot/dialogue/memory"
)

func TestNativeFlow(t *testing.T) {
	b, err := telego.NewBot("123456:" + strings.Repeat("x", 35))
	if err != nil {
		t.Fatal(err)
	}
	e, err := dialogue.New[leadStep, leadData](memory.New(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	f, err := dialogue.NewFlow(e)
	if err != nil {
		t.Fatal(err)
	}
	key := dialogue.Key{BotID: 1, ChatID: 2, UserID: 3, Flow: "draft"}
	if _, ok, err := e.Start(t.Context(), key, "name", leadData{}); err != nil || !ok {
		t.Fatal(ok, err)
	}
	injected := errors.New("step failure")
	if err = f.On("name", func(ctx *telegohandler.Context, u telego.Update, s dialogue.Session[leadStep, leadData]) error {
		return injected
	}); err != nil {
		t.Fatal(err)
	}
	root := &telegohandler.HandlerGroup{}
	root.Handle(func(c *telegohandler.Context, u telego.Update) error {
		handled, err := f.Handle(c, u, key)
		if !handled {
			t.Error("active session not handled")
		}
		return err
	})
	if err = root.HandleUpdate(t.Context(), b, telego.Update{UpdateID: 1}); !errors.Is(err, injected) {
		t.Fatal(err)
	}
}
