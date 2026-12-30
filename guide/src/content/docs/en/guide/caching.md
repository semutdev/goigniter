---
title: Caching
description: Cache expensive queries and computations in memory or on disk with TTL support in Goigniter.
sidebar:
  badge:
    text: New
    variant: tip
---

Goigniter provides a unified caching library (`system/libraries/cache`) with thread-safe **Memory** and **File** drivers, TTL expiration, and type-safe generic helpers — all with zero external dependencies.

## Drivers

### In-Memory Store (`MemoryStore`)

Fast intra-process cache with automatic background eviction of expired keys:

```go
import (
	"time"
	"github.com/semutdev/goigniter/system/libraries/cache"
)

store := cache.NewMemory(1 * time.Minute) // cleanup interval
defer store.Close()
```

### Persistent File Store (`FileStore`)

Persists JSON-encoded entries across restarts using atomic file writes and SHA-256 hashed filenames (safe for arbitrary keys such as `"users:42/permissions"`):

```go
store, err := cache.NewFile("./storage/cache")
if err != nil {
	panic(err)
}
```

Both drivers implement the `cache.Store` interface (`Get`, `Set`, `Delete`, `Has`, `Flush`, `Remember`).

## Basic Operations

```go
// Store for 5 minutes (pass 0 for no expiration)
_ = store.Set("site:tagline", "Fast like Go", 5*time.Minute)

// Check & retrieve
if store.Has("site:tagline") {
	val, ok := store.Get("site:tagline")
	_ = val
	_ = ok
}

// Delete single key or flush entire store
_ = store.Delete("site:tagline")
_ = store.Flush()
```

## Type-Safe `RememberAs` & `GetAs`

Use `cache.RememberAs[T]` to fetch from cache or compute and store on a cache miss in one call — works identically across `MemoryStore` and `FileStore`:

```go
featured, err := cache.RememberAs[[]models.Product](
	store,
	"products:featured",
	10*time.Minute,
	func() ([]models.Product, error) {
		return database.GetAll[models.Product](
			config.DB.Table("products").Where("featured", true).Limit(8),
		)
	},
)
```

Retrieve a typed struct directly without running a loader callback:

```go
if user, ok := cache.GetAs[models.User](store, "user:42"); ok {
	// user is models.User
}
```

---

Next: [Email (SMTP)](/en/guide/email) for sending transactional emails and attachments.
