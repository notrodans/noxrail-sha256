package ui_test

import (
	"testing"

	"github.com/notrodans/noxrail/telegram/bot/callback"
	"github.com/notrodans/noxrail/telegram/bot/ui"
)

func TestComponents(t *testing.T) {
	c, err := callback.Int("page")
	if err != nil {
		t.Fatal(err)
	}
	keys, err := ui.Pagination(1, 3, c)
	if err != nil || len(keys.InlineKeyboard) != 1 || len(keys.InlineKeyboard[0]) != 2 {
		t.Fatal(keys, err)
	}
	if keys.InlineKeyboard[0][0].CallbackData != "page:0" || keys.InlineKeyboard[0][1].CallbackData != "page:2" {
		t.Fatal(keys)
	}
	keys, err = ui.Pagination(0, 1, c)
	if err != nil || len(keys.InlineKeyboard) != 0 {
		t.Fatal(keys, err)
	}
	keys, err = ui.Selection([]ui.Choice[int]{{Text: "first", Value: 1, Selected: true}}, c)
	if err != nil || keys.InlineKeyboard[0][0].Text != "✓ first" {
		t.Fatal(keys, err)
	}
	keys, err = ui.Confirmation(ui.Choice[int]{Text: "Yes", Value: 1}, ui.Choice[int]{Text: "No", Value: 0}, c)
	if err != nil || len(keys.InlineKeyboard[0]) != 2 {
		t.Fatal(keys, err)
	}
}
