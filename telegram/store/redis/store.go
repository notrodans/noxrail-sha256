// Package redis stores dialogue state using Redis WATCH transactions and TTL.
package redis

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	rdb "github.com/redis/go-redis/v9"
)

// Store implements atomic namespaced dialogue records with server-side TTL.
type Store struct {
	client rdb.UniversalClient
	prefix string
}

var _ dialogue.Store = (*Store)(nil)

// New takes a caller-owned Redis client and a namespace unique to this deployment.
// Redis persistence and eviction policies determine survival across outages.
func New(client rdb.UniversalClient, prefix string) (*Store, error) {
	if client == nil || prefix == "" {
		return nil, errors.New("redis dialogue: client and namespace required")
	}
	return &Store{client: client, prefix: prefix + ":"}, nil
}
func (s *Store) key(k dialogue.Key) string { return s.prefix + k.StorageKey() }

type getter interface {
	Get(context.Context, string) *rdb.StringCmd
}

func read(ctx context.Context, c getter, key string) (dialogue.Record, error) {
	var record dialogue.Record
	raw, err := c.Get(ctx, key).Bytes()
	if errors.Is(err, rdb.Nil) {
		return record, nil
	}
	if err != nil {
		return record, err
	}
	err = json.Unmarshal(raw, &record)
	return record, err
}

func (s *Store) Load(ctx context.Context, key dialogue.Key, now time.Time) (dialogue.Record, bool, error) {
	if err := key.Validate(); err != nil {
		return dialogue.Record{}, false, err
	}
	r, err := read(ctx, s.client, s.key(key))
	if err != nil || !r.Live(now) {
		return dialogue.Record{}, false, err
	}
	return r, true, nil
}

func (s *Store) Create(ctx context.Context, key dialogue.Key, r dialogue.Record, now time.Time) (bool, error) {
	if err := dialogue.ValidateWrite(key, r, now); err != nil {
		return false, err
	}
	return s.write(ctx, key, dialogue.Revision{}, &r, now, true)
}
func (s *Store) CompareAndSwap(ctx context.Context, key dialogue.Key, expected dialogue.Revision, next *dialogue.Record, now time.Time) (bool, error) {
	if err := dialogue.ValidateReplacement(key, expected, next, now); err != nil {
		return false, err
	}
	return s.write(ctx, key, expected, next, now, false)
}
func (s *Store) write(ctx context.Context, key dialogue.Key, expected dialogue.Revision, next *dialogue.Record, now time.Time, create bool) (bool, error) {
	k := s.key(key)
	var raw []byte
	var err error
	if next != nil {
		raw, err = json.Marshal(next)
		if err != nil {
			return false, err
		}
	}
	changed := false
	err = s.client.Watch(ctx, func(tx *rdb.Tx) error {
		old, err := read(ctx, tx, k)
		if err != nil {
			return err
		}
		if create {
			if old.Live(now) {
				return nil
			}
		} else {
			if !old.Live(now) || old.Revision != expected {
				return nil
			}
		}
		_, err = tx.TxPipelined(ctx, func(pipe rdb.Pipeliner) error {
			if next == nil {
				pipe.Del(ctx, k)
			} else {
				pipe.Set(ctx, k, raw, next.ExpiresAt.Sub(now))
			}
			return nil
		})
		if err == nil {
			changed = true
		}
		return err
	}, k)
	if errors.Is(err, rdb.TxFailedErr) {
		return false, nil
	}
	return changed && err == nil, err
}
