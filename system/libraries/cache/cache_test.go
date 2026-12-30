package cache

import (
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

type sampleCachedUser struct {
	ID   int64  `json:"id"`
	Name string `json:"name"`
}

func runStoreSuite(t *testing.T, name string, store Store) {
	t.Helper()
	t.Run(name, func(t *testing.T) {
		// Basic Set / Get / Has / Delete
		if err := store.Set("greeting", "hello", time.Minute); err != nil {
			t.Fatalf("Set failed: %v", err)
		}
		if !store.Has("greeting") {
			t.Error("expected Has(greeting) == true")
		}
		got, ok := store.Get("greeting")
		if !ok || got != "hello" {
			t.Errorf("Get(greeting) = %v, %v", got, ok)
		}

		if err := store.Delete("greeting"); err != nil {
			t.Fatalf("Delete failed: %v", err)
		}
		if store.Has("greeting") {
			t.Error("expected Has(greeting) == false after Delete")
		}

		// TTL expiration
		if err := store.Set("ephemeral", "bye", 30*time.Millisecond); err != nil {
			t.Fatal(err)
		}
		time.Sleep(55 * time.Millisecond)
		if _, ok := store.Get("ephemeral"); ok {
			t.Error("expected ephemeral key to expire")
		}

		// Typed struct RememberAs & GetAs (including unsafe path characters in key)
		var calls int32
		key := "../../users:42/profile"
		u1, err := RememberAs[sampleCachedUser](store, key, time.Minute, func() (sampleCachedUser, error) {
			atomic.AddInt32(&calls, 1)
			return sampleCachedUser{ID: 42, Name: "Jane"}, nil
		})
		if err != nil || u1.ID != 42 || u1.Name != "Jane" {
			t.Fatalf("RememberAs 1 = %+v err=%v", u1, err)
		}

		u2, err := RememberAs[sampleCachedUser](store, key, time.Minute, func() (sampleCachedUser, error) {
			atomic.AddInt32(&calls, 1)
			return sampleCachedUser{ID: 99, Name: "ShouldNotRun"}, nil
		})
		if err != nil || u2.ID != 42 || atomic.LoadInt32(&calls) != 1 {
			t.Errorf("RememberAs 2 should hit cache: u2=%+v calls=%d err=%v", u2, calls, err)
		}

		// Concurrent reads & writes
		var wg sync.WaitGroup
		for i := 0; i < 24; i++ {
			wg.Add(1)
			go func(idx int) {
				defer wg.Done()
				k := fmt.Sprintf("k-%d", idx%6)
				_ = store.Set(k, idx, time.Minute)
				_, _ = store.Get(k)
				_ = store.Has(k)
			}(i)
		}
		wg.Wait()

		// Flush
		if err := store.Flush(); err != nil {
			t.Fatalf("Flush failed: %v", err)
		}
		if store.Has(key) {
			t.Error("expected Flush to clear cached user")
		}
	})
}

func TestMemoryAndFileStores(t *testing.T) {
	mem := NewMemory(50 * time.Millisecond)
	defer mem.Close()
	runStoreSuite(t, "memory", mem)

	fs, err := NewFile(t.TempDir())
	if err != nil {
		t.Fatalf("NewFile failed: %v", err)
	}
	runStoreSuite(t, "file", fs)
}
