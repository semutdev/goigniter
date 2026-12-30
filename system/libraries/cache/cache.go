// Package cache provides a unified caching interface with zero-dependency
// in-memory and persistent file drivers supporting TTL expiration and Remember helpers.
package cache

import (
	"encoding/json"
	"time"
)

// Store defines the common contract for all cache drivers.
// A ttl <= 0 stores the entry without expiration.
type Store interface {
	Get(key string) (any, bool)
	Set(key string, value any, ttl time.Duration) error
	Delete(key string) error
	Has(key string) bool
	Flush() error
	Remember(key string, ttl time.Duration, fn func() (any, error)) (any, error)
}

// rawJSONGetter is implemented by JSON-backed stores (such as FileStore) so
// GetAs[T] and RememberAs[T] can unmarshal directly into typed structs.
type rawJSONGetter interface {
	getRawJSON(key string) (json.RawMessage, bool)
}

// GetAs retrieves key from store and converts it into T (supporting both in-memory values and JSON file stores).
func GetAs[T any](store Store, key string) (T, bool) {
	var zero T
	if store == nil {
		return zero, false
	}

	if rg, ok := store.(rawJSONGetter); ok {
		raw, found := rg.getRawJSON(key)
		if !found {
			return zero, false
		}
		var out T
		if err := json.Unmarshal(raw, &out); err != nil {
			return zero, false
		}
		return out, true
	}

	val, found := store.Get(key)
	if !found {
		return zero, false
	}
	if typed, ok := val.(T); ok {
		return typed, true
	}
	// Fallback via JSON roundtrip when numeric/map types differ
	b, err := json.Marshal(val)
	if err != nil {
		return zero, false
	}
	var out T
	if err := json.Unmarshal(b, &out); err != nil {
		return zero, false
	}
	return out, true
}

// RememberAs returns the cached value for key as T if present, or computes it via fn,
// stores it with ttl, and returns the result.
func RememberAs[T any](store Store, key string, ttl time.Duration, fn func() (T, error)) (T, error) {
	if existing, ok := GetAs[T](store, key); ok {
		return existing, nil
	}
	var zero T
	computed, err := fn()
	if err != nil {
		return zero, err
	}
	if err := store.Set(key, computed, ttl); err != nil {
		return computed, err
	}
	return computed, nil
}
