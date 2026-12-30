package cache

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

const cacheFileSuffix = ".cache.json"

type fileEnvelope struct {
	ExpiresAt int64           `json:"expires_at"` // UnixNano; 0 means never expires
	Payload   json.RawMessage `json:"payload"`
}

// FileStore is a thread-safe persistent file cache Store.
// Keys are SHA-256 hashed so arbitrary key strings (e.g. "users:1/profile") are safe across all filesystems.
type FileStore struct {
	mu  sync.RWMutex
	dir string
}

// NewFile creates a FileStore storing JSON cache entries inside dir.
func NewFile(dir string) (*FileStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("cache: directory path is required")
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("cache: create directory %s: %w", dir, err)
	}
	return &FileStore{dir: dir}, nil
}

func (s *FileStore) pathForKey(key string) string {
	sum := sha256.Sum256([]byte(key))
	return filepath.Join(s.dir, hex.EncodeToString(sum[:])+cacheFileSuffix)
}

func (s *FileStore) getRawJSON(key string) (json.RawMessage, bool) {
	p := s.pathForKey(key)
	now := time.Now().UnixNano()

	s.mu.RLock()
	raw, err := os.ReadFile(p)
	s.mu.RUnlock()
	if err != nil {
		return nil, false
	}

	var env fileEnvelope
	if err := json.Unmarshal(raw, &env); err != nil {
		return nil, false
	}
	if env.ExpiresAt > 0 && now > env.ExpiresAt {
		s.mu.Lock()
		_ = os.Remove(p)
		s.mu.Unlock()
		return nil, false
	}
	return env.Payload, true
}

// Get retrieves the decoded JSON value for key if present and unexpired.
// Use cache.GetAs[T](store, key) to unmarshal directly into a Go struct.
func (s *FileStore) Get(key string) (any, bool) {
	payload, ok := s.getRawJSON(key)
	if !ok {
		return nil, false
	}
	var val any
	if err := json.Unmarshal(payload, &val); err != nil {
		return nil, false
	}
	return val, true
}

// Set serializes value as JSON and writes it atomically to disk with ttl (ttl <= 0 means no expiration).
func (s *FileStore) Set(key string, value any, ttl time.Duration) error {
	payload, err := json.Marshal(value)
	if err != nil {
		return fmt.Errorf("cache: marshal value for %q: %w", key, err)
	}

	var exp int64
	if ttl > 0 {
		exp = time.Now().Add(ttl).UnixNano()
	}

	raw, err := json.Marshal(fileEnvelope{
		ExpiresAt: exp,
		Payload:   payload,
	})
	if err != nil {
		return err
	}

	dest := s.pathForKey(key)

	s.mu.Lock()
	defer s.mu.Unlock()

	if err := os.MkdirAll(s.dir, 0o750); err != nil {
		return err
	}
	tmp, err := os.CreateTemp(s.dir, ".tmp-*.cache")
	if err != nil {
		return fmt.Errorf("cache: temp file: %w", err)
	}
	tmpName := tmp.Name()

	if _, err := tmp.Write(raw); err != nil {
		_ = tmp.Close()
		_ = os.Remove(tmpName)
		return err
	}
	if err := tmp.Close(); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	if err := os.Rename(tmpName, dest); err != nil {
		_ = os.Remove(tmpName)
		return err
	}
	return nil
}

// Delete removes the cache file for key (if it exists).
func (s *FileStore) Delete(key string) error {
	p := s.pathForKey(key)
	s.mu.Lock()
	err := os.Remove(p)
	s.mu.Unlock()
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// Has reports whether key exists on disk and has not expired.
func (s *FileStore) Has(key string) bool {
	_, ok := s.getRawJSON(key)
	return ok
}

// Flush removes all cache entries managed by this FileStore.
func (s *FileStore) Flush() error {
	s.mu.Lock()
	defer s.mu.Unlock()

	entries, err := os.ReadDir(s.dir)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil
		}
		return err
	}
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), cacheFileSuffix) {
			_ = os.Remove(filepath.Join(s.dir, entry.Name()))
		}
	}
	return nil
}

// Remember returns the cached value for key if present; otherwise it invokes fn,
// stores the result with ttl, and returns it.
func (s *FileStore) Remember(key string, ttl time.Duration, fn func() (any, error)) (any, error) {
	if val, ok := s.Get(key); ok {
		return val, nil
	}
	val, err := fn()
	if err != nil {
		return nil, err
	}
	if err := s.Set(key, val, ttl); err != nil {
		return val, err
	}
	return val, nil
}
