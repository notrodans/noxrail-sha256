// Package callback provides stateless, typed Telegram callback data.
package callback

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/mymmrac/telego"
	"github.com/mymmrac/telego/telegohandler"
)

// MaxBytes is the Telegram limit for the complete callback payload.
const MaxBytes = 64

var prefixPattern = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)

// Codec uses explicit Go functions instead of a reflection-based schema. The
// prefix disambiguates handlers; the entire encoded value must fit 64 bytes.
type Codec[T any] struct {
	prefix string
	encode func(T) (string, error)
	decode func(string) (T, error)
}

// New creates a codec for a non-empty namespace and explicit encoding functions.
func New[T any](prefix string, encode func(T) (string, error), decode func(string) (T, error)) (Codec[T], error) {
	if !prefixPattern.MatchString(prefix) || len(prefix)+1 > MaxBytes || encode == nil || decode == nil {
		return Codec[T]{}, errors.New("callback: invalid codec configuration")
	}
	return Codec[T]{prefix: prefix + ":", encode: encode, decode: decode}, nil
}

// Encode prefixes the value and validates the complete UTF-8 wire payload.
func (c Codec[T]) Encode(value T) (string, error) {
	if c.encode == nil {
		return "", errors.New("callback: uninitialized codec")
	}
	body, err := c.encode(value)
	if err != nil {
		return "", err
	}
	wire := c.prefix + body
	if !utf8.ValidString(wire) {
		return "", errors.New("callback: invalid UTF-8")
	}
	if len(wire) > MaxBytes {
		return "", fmt.Errorf("callback: encoded payload exceeds %d bytes", MaxBytes)
	}
	return wire, nil
}

// Match reports whether data belongs to this namespace, not whether it decodes.
func (c Codec[T]) Match(data string) bool { return c.prefix != "" && strings.HasPrefix(data, c.prefix) }

// Decode validates the namespace, byte length and UTF-8 before parsing the body.
func (c Codec[T]) Decode(data string) (T, error) {
	var zero T
	if !c.Match(data) || len(data) > MaxBytes || !utf8.ValidString(data) || c.decode == nil {
		return zero, errors.New("callback: invalid payload")
	}
	return c.decode(strings.TrimPrefix(data, c.prefix))
}

// Button builds a native inline button with a typed payload.
func (c Codec[T]) Button(text string, value T) (telego.InlineKeyboardButton, error) {
	data, err := c.Encode(value)
	if err != nil {
		return telego.InlineKeyboardButton{}, err
	}
	return telego.InlineKeyboardButton{Text: text, CallbackData: data}, nil
}

// Predicate selects callbacks in this codec namespace for Telego routing.
func (c Codec[T]) Predicate() telegohandler.Predicate {
	return func(_ context.Context, u telego.Update) bool {
		return u.CallbackQuery != nil && c.Match(u.CallbackQuery.Data)
	}
}

// Handler adapts a typed function to the native Telego callback handler. A
// decode failure is passed to onInvalid; business validation is the caller's
// responsibility. Returning nil means the invalid input was handled.
// A nil typed handler is a registration error and panics.
func (c Codec[T]) Handler(fn func(*telegohandler.Context, telego.CallbackQuery, T) error, onInvalid func(*telegohandler.Context, telego.CallbackQuery, error) error) telegohandler.CallbackQueryHandler {
	if fn == nil {
		panic("callback: nil handler")
	}
	return func(ctx *telegohandler.Context, q telego.CallbackQuery) error {
		value, err := c.Decode(q.Data)
		if err != nil {
			if onInvalid != nil {
				return onInvalid(ctx, q, err)
			}
			return err
		}
		return fn(ctx, q, value)
	}
}

// Int encodes integer values in base 10.
func Int(prefix string) (Codec[int], error) {
	return New(prefix, func(v int) (string, error) { return strconv.Itoa(v), nil }, strconv.Atoi)
}
