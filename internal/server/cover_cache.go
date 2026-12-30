package server

import (
	"sync"
)

type coverEntry struct {
	data []byte
	mime string
	ok   bool
}

// coverCacheStore is a tiny bounded cache of extracted cover images keyed by file path.
type coverCacheStore struct {
	mu      sync.Mutex
	max     int
	entries map[string]coverEntry
	order   []string
}

func newCoverCacheStore(maxEntries int) *coverCacheStore {
	if maxEntries <= 0 {
		maxEntries = 32
	}
	return &coverCacheStore{
		max:     maxEntries,
		entries: make(map[string]coverEntry),
	}
}

// getOrLoad returns a cached cover or loads it via loader and caches the result
// (including negative results, so missing covers are not re-parsed on every request).
func (c *coverCacheStore) getOrLoad(key string, loader func() ([]byte, string, bool)) ([]byte, string, bool) {
	c.mu.Lock()
	if entry, ok := c.entries[key]; ok {
		c.mu.Unlock()
		return entry.data, entry.mime, entry.ok
	}
	c.mu.Unlock()

	data, mime, ok := loader()

	c.mu.Lock()
	if _, exists := c.entries[key]; !exists {
		c.entries[key] = coverEntry{data: data, mime: mime, ok: ok}
		c.order = append(c.order, key)
		for len(c.order) > c.max {
			evict := c.order[0]
			c.order = c.order[1:]
			delete(c.entries, evict)
		}
	}
	entry := c.entries[key]
	c.mu.Unlock()
	return entry.data, entry.mime, entry.ok
}