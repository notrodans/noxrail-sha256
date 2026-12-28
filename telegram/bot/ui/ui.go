// Package ui builds small stateless native Telegram inline keyboards.
package ui

import (
	"errors"

	"github.com/mymmrac/telego"
	"github.com/notrodans/noxrail/telegram/bot/callback"
)

// Pagination produces previous/next controls; page indexes are zero-based.
func Pagination(page, pages int, codec callback.Codec[int]) (telego.InlineKeyboardMarkup, error) {
	if pages <= 0 || page < 0 || page >= pages {
		return telego.InlineKeyboardMarkup{}, errors.New("ui: invalid page")
	}
	var row []telego.InlineKeyboardButton
	if page > 0 {
		b, err := codec.Button("‹", page-1)
		if err != nil {
			return telego.InlineKeyboardMarkup{}, err
		}
		row = append(row, b)
	}
	if page < pages-1 {
		b, err := codec.Button("›", page+1)
		if err != nil {
			return telego.InlineKeyboardMarkup{}, err
		}
		row = append(row, b)
	}
	if len(row) == 0 {
		return telego.InlineKeyboardMarkup{}, nil
	}
	return telego.InlineKeyboardMarkup{InlineKeyboard: [][]telego.InlineKeyboardButton{row}}, nil
}

// Choice carries display data and an application-owned callback value.
type Choice[T any] struct {
	Text     string
	Value    T
	Selected bool
}

// Selection renders supplied choices; the app owns selected values and decides
// single/multiple choice semantics.
func Selection[T any](choices []Choice[T], codec callback.Codec[T]) (telego.InlineKeyboardMarkup, error) {
	rows := make([][]telego.InlineKeyboardButton, 0, len(choices))
	for _, c := range choices {
		label := c.Text
		if c.Selected {
			label = "✓ " + label
		}
		b, err := codec.Button(label, c.Value)
		if err != nil {
			return telego.InlineKeyboardMarkup{}, err
		}
		rows = append(rows, []telego.InlineKeyboardButton{b})
	}
	return telego.InlineKeyboardMarkup{InlineKeyboard: rows}, nil
}

// Confirmation renders two explicit actions; the application owns their semantics.
func Confirmation[T any](yes, no Choice[T], codec callback.Codec[T]) (telego.InlineKeyboardMarkup, error) {
	y, err := codec.Button(yes.Text, yes.Value)
	if err != nil {
		return telego.InlineKeyboardMarkup{}, err
	}
	n, err := codec.Button(no.Text, no.Value)
	if err != nil {
		return telego.InlineKeyboardMarkup{}, err
	}
	return telego.InlineKeyboardMarkup{InlineKeyboard: [][]telego.InlineKeyboardButton{{y, n}}}, nil
}
