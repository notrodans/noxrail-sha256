package callback_test

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/notrodans/noxrail/telegram/bot/callback"
)

type page struct{ Value string }

func TestRoundtripAndWholePayloadLimit(t *testing.T) {
	c, err := callback.New("page", func(p page) (string, error) { return p.Value, nil }, func(s string) (page, error) { return page{s}, nil })
	if err != nil {
		t.Fatal(err)
	}
	wire, err := c.Encode(page{strings.Repeat("a", 59)})
	if err != nil || len(wire) != 64 {
		t.Fatal(len(wire), err)
	}
	got, err := c.Decode(wire)
	if err != nil || got.Value != strings.Repeat("a", 59) {
		t.Fatal(got, err)
	}
	if _, err = c.Encode(page{strings.Repeat("a", 60)}); err == nil {
		t.Fatal("ignored prefix length")
	}
	if _, err = c.Encode(page{strings.Repeat("界", 20)}); err == nil {
		t.Fatal("counted characters instead of bytes")
	}
	for _, bad := range []string{"pagex:3", "page3", "bad:3", "page:" + strings.Repeat("a", 60)} {
		if _, err = c.Decode(bad); err == nil {
			t.Fatalf("accepted %q", bad)
		}
	}
	button, err := c.Button("next", page{"3"})
	if err != nil || button.CallbackData != "page:3" {
		t.Fatal(button, err)
	}
}

func TestInt(t *testing.T) {
	c, err := callback.Int("p")
	if err != nil {
		t.Fatal(err)
	}
	wire, err := c.Encode(42)
	if err != nil || wire != "p:42" {
		t.Fatal(wire, err)
	}
	if n, err := c.Decode(wire); err != nil || n != 42 {
		t.Fatal(n, err)
	}
	if _, err := c.Decode("p:bad"); err == nil {
		t.Fatal("accepted nonnumeric input")
	}
}

func TestRejectInvalidUTF8(t *testing.T) {
	c, err := callback.New("draft", func(v string) (string, error) { return v, nil }, func(v string) (string, error) { return v, nil })
	if err != nil {
		t.Fatal(err)
	}
	bad := string([]byte{0xff})
	if _, err = c.Encode(bad); err == nil {
		t.Error("accepted a value that JSON cannot preserve")
	}
	if _, err = c.Decode("draft:" + bad); err == nil {
		t.Error("accepted invalid incoming UTF-8")
	}
}

func FuzzCodecRoundtrip(f *testing.F) {
	f.Add("hello")
	f.Add(strings.Repeat("界", 19))
	f.Add(string([]byte{0xff}))
	f.Add("")
	c, err := callback.New("draft", func(v string) (string, error) { return v, nil }, func(v string) (string, error) { return v, nil })
	if err != nil {
		f.Fatal(err)
	}
	f.Fuzz(func(t *testing.T, body string) {
		wire, err := c.Encode(body)
		wantValid := utf8.ValidString(body) && len("draft:")+len(body) <= callback.MaxBytes
		if !wantValid {
			if err == nil {
				t.Fatal("invalid body accepted")
			}
			return
		}
		if err != nil {
			t.Fatal(err)
		}
		decoded, err := c.Decode(wire)
		if err != nil || decoded != body {
			t.Fatalf("roundtrip=%q err=%v", decoded, err)
		}
	})
}
