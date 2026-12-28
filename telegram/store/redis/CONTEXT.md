# Redis dialogue store

Stores namespaced records through a caller-owned Redis client. WATCH and EXEC protect
creation, revision replacement and deletion from concurrent writers. Transaction
conflicts return false; other failures propagate to the caller.
Records are logically expired based on the supplied clock and have server TTL.
The application owns Redis deployment, namespace, persistence, eviction policy,
connection lifecycle and recovery. Server expiry, eviction or data loss can make a
dialogue absent; Redis is not authoritative business data.

## Composition

Configure a caller-owned go-redis client using the application's Redis connection settings:

```go
opts, err := redis.ParseURL(redisURL)
if err != nil { return err }
client := redis.NewClient(opts)
defer client.Close()
store, err := redisstore.New(client, "my-app:dialogue")
if err != nil { return err }
engine, err := dialogue.New[Step, Draft](store, 10*time.Minute)
```

Here redis is github.com/redis/go-redis/v9, redisstore is this module, and
Step and Draft are application-defined types. Use the same namespace across instances
of the same deployment; choose different namespaces for independent applications.
