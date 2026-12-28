package dialogue_test

import (
	"testing"
	"time"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	"github.com/notrodans/noxrail/telegram/bot/dialogue/memory"
)

type leadStep string
type leadData struct{ Name string }

func TestTypedSession(t *testing.T) {
	ctx := t.Context()
	e, err := dialogue.New[leadStep, leadData](memory.New(), time.Minute)
	if err != nil {
		t.Fatal(err)
	}
	key := dialogue.Key{BotID: 1, ChatID: 7, UserID: 8, Flow: "lead"}
	started, ok, err := e.Start(ctx, key, "name", leadData{})
	if err != nil || !ok {
		t.Fatal(started, ok, err)
	}
	next, ok, err := e.Transition(ctx, key, started.Revision, "confirm", leadData{Name: "Alice"})
	if err != nil || !ok {
		t.Fatal(next, ok, err)
	}
	if _, ok, err := e.Transition(ctx, key, started.Revision, "confirm", leadData{Name: "Bob"}); err != nil || ok {
		t.Fatal(ok, err)
	}
	got, ok, err := e.Load(ctx, key)
	if err != nil || !ok || got.Step != "confirm" || got.Data.Name != "Alice" {
		t.Fatal(got, ok, err)
	}
	if ok, err := e.Finish(ctx, key, next.Revision); err != nil || !ok {
		t.Fatal(ok, err)
	}
	again, ok, err := e.Start(ctx, key, "name", leadData{})
	if err != nil || !ok || again.Revision.Session == started.Revision.Session {
		t.Fatal(again, ok, err)
	}
	if ok, err := e.Finish(ctx, key, started.Revision); err != nil || ok {
		t.Fatal(ok, err)
	}
}
