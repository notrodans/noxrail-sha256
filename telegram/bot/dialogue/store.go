// Package dialogue implements versioned, typed presentation state.
package dialogue

import (
	"context"
	"errors"
	"fmt"
	"time"
)

// Key scopes an independently versioned dialogue to a bot, chat, user, topic and flow.
// ChatID may be negative (group); TopicID zero means no specific topic.
type Key struct {
	BotID, ChatID, UserID int64
	TopicID               int
	Flow                  string
}

// Validate rejects keys that cannot identify a bot-scoped dialogue.
func (k Key) Validate() error {
	if k.BotID <= 0 || k.ChatID == 0 || k.UserID <= 0 || k.TopicID < 0 || k.Flow == "" {
		return errors.New("dialogue: invalid key")
	}
	return nil
}

// StorageKey uses a length-delimited flow, preventing ambiguous names.
func (k Key) StorageKey() string {
	return fmt.Sprintf("%d:%d:%d:%d:%d:%s", k.BotID, k.ChatID, k.UserID, k.TopicID, len(k.Flow), k.Flow)
}

// Revision prevents stale state writes, including a late write to a new session
// with the same key after the previous session expired.
type Revision struct {
	Session string
	Version uint64
}

// Record contains the serialized presentation state and its concurrency metadata.
type Record struct {
	Revision  Revision
	ExpiresAt time.Time
	Payload   []byte
}

// Live reports whether the record identifies an unexpired session.
func (r Record) Live(now time.Time) bool {
	return r.Revision.Session != "" && r.Revision.Version > 0 && r.ExpiresAt.After(now)
}

// Store implementations atomically compare the complete revision of a live
// record. An expired record behaves as absent. A nil replacement deletes the
// current live record. False means no change was made; callers may reload.
type Store interface {
	Load(ctx context.Context, key Key, now time.Time) (Record, bool, error)
	Create(ctx context.Context, key Key, value Record, now time.Time) (bool, error)
	CompareAndSwap(ctx context.Context, key Key, expected Revision, replacement *Record, now time.Time) (bool, error)
}

// ValidateWrite helps adapters enforce the store contract consistently.
func ValidateWrite(key Key, r Record, now time.Time) error {
	if err := key.Validate(); err != nil {
		return err
	}
	if !r.Live(now) {
		return errors.New("dialogue: invalid or expired record")
	}
	return nil
}

// ValidateReplacement rejects inconsistent advances before writing.
func ValidateReplacement(key Key, expected Revision, next *Record, now time.Time) error {
	if err := key.Validate(); err != nil {
		return err
	}
	if expected.Session == "" || expected.Version == 0 {
		return errors.New("dialogue: invalid expected revision")
	}
	if next == nil {
		return nil
	}
	if err := ValidateWrite(key, *next, now); err != nil {
		return err
	}
	if expected.Version == ^uint64(0) || next.Revision.Session != expected.Session || next.Revision.Version != expected.Version+1 {
		return errors.New("dialogue: replacement must advance the same session revision")
	}
	return nil
}
