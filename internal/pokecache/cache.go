package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	mu       sync.Mutex
	store    map[string]cacheEntry
	interval time.Duration
	stopCh   chan struct{}
}

// NewCache creates a cache and starts a background reap loop.
// Entries older than interval are removed every interval tick.
func NewCache(interval time.Duration) *Cache {
	c := &Cache{
		store:    make(map[string]cacheEntry),
		interval: interval,
		stopCh:   make(chan struct{}),
	}
	go c.reapLoop()
	return c
}

// Add inserts/overwrites a value under key.
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// copy to avoid external mutation
	buf := make([]byte, len(val))
	copy(buf, val)
	c.store[key] = cacheEntry{
		createdAt: time.Now(),
		val:       buf,
	}
}

// Get returns a copy of the value and true if found.
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.store[key]
	if !ok {
		return nil, false
	}
	// return a copy so callers can’t mutate cached data
	buf := make([]byte, len(entry.val))
	copy(buf, entry.val)
	return buf, true
}

// Stop stops the reap loop (optional for CLIs; handy for tests).
func (c *Cache) Stop() {
	select {
	case <-c.stopCh:
		// already closed
	default:
		close(c.stopCh)
	}
}

func (c *Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			c.reap()
		case <-c.stopCh:
			return
		}
	}
}

func (c *Cache) reap() {
	c.mu.Lock()
	defer c.mu.Unlock()
	now := time.Now()
	for k, v := range c.store {
		if now.Sub(v.createdAt) > c.interval {
			delete(c.store, k)
		}
	}
}

