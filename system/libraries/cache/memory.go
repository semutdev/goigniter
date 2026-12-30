package cache

import (
	"sync"
	"time"
)

type memoryItem struct {
	value     any
	expiresAt int64 // UnixNano; 0 means never expires
}

func (it memoryItem) expired(nowNano int64) bool {
	return it.expiresAt > 0 && nowNano > it.expiresAt
}

// MemoryStore is a thread-safe in-memory cache Store with TTL support and optional background eviction.
type MemoryStore struct {
	mu       sync.RWMutex
	items    map[string]memoryItem
	stopCh   chan struct{}
	stopOnce sync.Once
}

// NewMemory creates a new in-memory cache store.
// By default a lightweight background janitor evicts expired entries every minute;
// pass 0 to disable background cleanup, and call Close() when discarding short-lived stores.
func NewMemory(cleanupInterval ...time.Duration) *MemoryStore {
	interval := time.Minute
	if len(cleanupInterval) > 0 {
		interval = cleanupInterval[0]
	}

	s := &MemoryStore{
		items:  make(map[string]memoryItem),
		stopCh: make(chan struct{}),
	}
	if interval > 0 {
		go s.janitor(interval)
	}
	return s
}

func (s *MemoryStore) janitor(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			s.Cleanup()
		case <-s.stopCh:
			return
		}
	}
}

// Close stops the background cleanup goroutine, if running.
func (s *MemoryStore) Close() {
	s.stopOnce.Do(func() {
		close(s.stopCh)
	})
}

// Cleanup removes all expired keys immediately.
func (s *MemoryStore) Cleanup() {
	now := time.Now().UnixNano()
	s.mu.Lock()
	for k, it := range s.items {
		if it.expired(now) {
			delete(s.items, k)
		}
	}
	s.mu.Unlock()
}

// Get retrieves a value by key if it exists and has not expired.
func (s *MemoryStore) Get(key string) (any, bool) {
	now := time.Now().UnixNano()
	s.mu.RLock()
	it, ok := s.items[key]
	s.mu.RUnlock()
	if !ok {
		return nil, false
	}
	if it.expired(now) {
		s.mu.Lock()
		// Re-check under write lock before deleting
		if cur, stillThere := s.items[key]; stillThere && cur.expired(now) {
			delete(s.items, key)
		}
		s.mu.Unlock()
		return nil, false
	}
	return it.value, true
}

// Set stores value under key with ttl (ttl <= 0 means no expiration).
func (s *MemoryStore) Set(key string, value any, ttl time.Duration) error {
	var exp int64
	if ttl > 0 {
		exp = time.Now().Add(ttl).UnixNano()
	}
	s.mu.Lock()
	s.items[key] = memoryItem{
		value:     value,
		expiresAt: exp,
	}
	s.mu.Unlock()
	return nil
}

// Delete removes key from the store.
func (s *MemoryStore) Delete(key string) error {
	s.mu.Lock()
	delete(s.items, key)
	s.mu.Unlock()
	return nil
}

// Has reports whether key exists and has not expired.
func (s *MemoryStore) Has(key string) bool {
	_, ok := s.Get(key)
	return ok
}

// Flush removes all entries from the store.
func (s *MemoryStore) Flush() error {
	s.mu.Lock()
	s.items = make(map[string]memoryItem)
	s.mu.Unlock()
	return nil
}

// Remember returns the cached value for key if present; otherwise it invokes fn
// (without holding internal locks), caches the result for ttl, and returns it.
func (s *MemoryStore) Remember(key string, ttl time.Duration, fn func() (any, error)) (any, error) {
	if val, ok := s.Get(key); ok {
		return val, nil
	}
	val, err := fn()
	if err != nil {
		return nil, err
	}
	_ = s.Set(key, val, ttl)
	return val, nil
}
