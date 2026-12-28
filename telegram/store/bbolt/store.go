// Package bbolt stores dialogue state in a caller-owned Bolt database.
package bbolt

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/notrodans/noxrail/telegram/bot/dialogue"
	bolt "go.etcd.io/bbolt"
)

// Store implements atomic dialogue records in a caller-owned bbolt bucket.
type Store struct {
	db     *bolt.DB
	bucket []byte
}

var _ dialogue.Store = (*Store)(nil)

// New creates the bucket in a caller-owned database. Close the DB at application shutdown.
func New(db *bolt.DB, bucket string) (*Store, error) {
	if db == nil || bucket == "" {
		return nil, errors.New("bbolt dialogue: database and bucket required")
	}
	s := &Store{db: db, bucket: []byte(bucket)}
	if err := db.Update(func(tx *bolt.Tx) error { _, err := tx.CreateBucketIfNotExists(s.bucket); return err }); err != nil {
		return nil, err
	}
	return s, nil
}

func read(b *bolt.Bucket, k []byte) (dialogue.Record, error) {
	var r dialogue.Record
	if raw := b.Get(k); raw != nil {
		if err := json.Unmarshal(raw, &r); err != nil {
			return r, err
		}
	}
	return r, nil
}

func (s *Store) Load(ctx context.Context, key dialogue.Key, now time.Time) (r dialogue.Record, ok bool, err error) {
	if err = key.Validate(); err != nil {
		return
	}
	if err = ctx.Err(); err != nil {
		return
	}
	err = s.db.View(func(tx *bolt.Tx) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		var e error
		r, e = read(tx.Bucket(s.bucket), []byte(key.StorageKey()))
		if e != nil {
			return e
		}
		ok = r.Live(now)
		if !ok {
			r = dialogue.Record{}
		}
		return nil
	})
	return
}

func (s *Store) Create(ctx context.Context, key dialogue.Key, r dialogue.Record, now time.Time) (bool, error) {
	if err := dialogue.ValidateWrite(key, r, now); err != nil {
		return false, err
	}
	raw, err := json.Marshal(r)
	if err != nil {
		return false, err
	}
	changed := false
	err = s.db.Update(func(tx *bolt.Tx) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		b := tx.Bucket(s.bucket)
		k := []byte(key.StorageKey())
		old, err := read(b, k)
		if err != nil {
			return err
		}
		if old.Live(now) {
			return nil
		}
		if err = b.Put(k, raw); err != nil {
			return err
		}
		changed = true
		return nil
	})
	return changed && err == nil, err
}

func (s *Store) CompareAndSwap(ctx context.Context, key dialogue.Key, expected dialogue.Revision, next *dialogue.Record, now time.Time) (bool, error) {
	if err := dialogue.ValidateReplacement(key, expected, next, now); err != nil {
		return false, err
	}
	var raw []byte
	var err error
	if next != nil {
		raw, err = json.Marshal(next)
		if err != nil {
			return false, err
		}
	}
	changed := false
	err = s.db.Update(func(tx *bolt.Tx) error {
		if err := ctx.Err(); err != nil {
			return err
		}
		b := tx.Bucket(s.bucket)
		k := []byte(key.StorageKey())
		old, err := read(b, k)
		if err != nil {
			return err
		}
		if !old.Live(now) || old.Revision != expected {
			return nil
		}
		if next == nil {
			err = b.Delete(k)
		} else {
			err = b.Put(k, raw)
		}
		if err != nil {
			return err
		}
		changed = true
		return nil
	})
	return changed && err == nil, err
}

// PurgeExpired deletes expired records in one transaction. Schedule it as
// application housekeeping when using persistent dialogue state.
func (s *Store) PurgeExpired(ctx context.Context, now time.Time) (int, error) {
	n := 0
	err := s.db.Update(func(tx *bolt.Tx) error {
		cursor := tx.Bucket(s.bucket).Cursor()
		for k, v := cursor.First(); k != nil; k, v = cursor.Next() {
			if err := ctx.Err(); err != nil {
				return err
			}
			var r dialogue.Record
			if err := json.Unmarshal(v, &r); err != nil {
				return err
			}
			if !r.Live(now) {
				if err := cursor.Delete(); err != nil {
					return err
				}
				n++
			}
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return n, nil
}
