# bbolt dialogue store

Stores dialogue records in a caller-provided Bolt database and named bucket.
Creation, CAS and deletion happen in write transactions. Expired records are absent
to consumers; PurgeExpired physically removes expired records from the bucket.
State survives closing and reopening the database. The application owns the open/close
lifecycle and scheduling housekeeping.

## Composition

The application opens the database and passes it to New:

```go
db, err := bolt.Open("state.bbolt", 0600, nil)
if err != nil { return err }
defer db.Close()
store, err := bboltstore.New(db, "dialogue")
if err != nil { return err }
engine, err := dialogue.New[Step, Draft](store, 10*time.Minute)
```

Here bolt is go.etcd.io/bbolt, bboltstore is this module, and Step and Draft are
application-defined types. Use the same database for independent dialogue buckets by
choosing their names explicitly. PurgeExpired is called by application housekeeping.
