package middleware_test

import (
	"strings"
	"testing"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
	"github.com/notrodans/noxrail/telegram/bot/middleware"
)

func TestRecover(t *testing.T) {
	b, err := telego.NewBot("123456:" + strings.Repeat("x", 35))
	if err != nil {
		t.Fatal(err)
	}
	group := &telegohandler.HandlerGroup{}
	group.Use(middleware.Recover)
	group.Handle(func(*telegohandler.Context, telego.Update) error { panic("private-payload") })
	err = group.HandleUpdate(t.Context(), b, telego.Update{UpdateID: 1})
	if err == nil || strings.Contains(err.Error(), "private-payload") {
		t.Fatalf("err=%v", err)
	}
}
