package memory_test

import (
	"fmt"
	"testing"
	"time"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	"github.com/notrodans/noxrail/telegram/bot/dialogue/memory"
)

func TestPurge(t *testing.T) {
	s := memory.New()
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
	if n, err := s.PurgeExpired(t.Context(), now.Add(2*time.Minute)); err != nil || n != 3 {
		t.Fatal(n, err)
	}
	if _, ok, err := s.Load(t.Context(), dialogue.Key{BotID: 1, ChatID: 2, UserID: 4, Flow: "test"}, now.Add(2*time.Minute)); err != nil || !ok {
		t.Fatal(ok, err)
	}
}
