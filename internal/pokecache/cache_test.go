package pokecache

import (
	"fmt"
	"testing"
	"time"
)

func TestAddGet(t *testing.T) {
	const interval = 5 * time.Second
	cases := []struct {
		key string
		val []byte
	}{
		{"https://example.com", []byte("testdata")},
		{"https://example.com/path", []byte("moretestdata")},
	}

	for i, cse := range cases {
		t.Run(fmt.Sprintf("case %d", i), func(t *testing.T) {
			cache := NewCache(interval)
			defer cache.Stop()

			cache.Add(cse.key, cse.val)
			val, ok := cache.Get(cse.key)
			if !ok {
				t.Fatalf("expected key to exist")
			}
			if string(val) != string(cse.val) {
				t.Fatalf("expected %q, got %q", string(cse.val), string(val))
			}

			// mutate returned val to ensure it doesn't affect cache
			val[0] = '?'
			val2, _ := cache.Get(cse.key)
			if string(val2) != string(cse.val) {
				t.Fatalf("cache value mutated by caller")
			}
		})
	}
}

func TestReapLoop(t *testing.T) {
	const base = 5 * time.Millisecond
	cache := NewCache(base)
	defer cache.Stop()

	cache.Add("https://example.com", []byte("testdata"))

	if _, ok := cache.Get("https://example.com"); !ok {
		t.Fatalf("expected key to exist immediately")
	}

	time.Sleep(base + 5*time.Millisecond)

	if _, ok := cache.Get("https://example.com"); ok {
		t.Fatalf("expected key to be reaped")
	}
}

