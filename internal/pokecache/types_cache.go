package pokecache

import (
	"time"
	"sync"
)

type Cache struct {
	mu		sync.Mutex
	cache 	map[string]cacheEntry
	interval 	time.Duration
}

type cacheEntry struct {
	createdAt	time.Time
	val			[]byte
}

func (c Cache) Add(key string, val []byte) {
	c.mu.Lock()
	entry := cacheEntry{
		createdAt: time.Now(),
		val: val,
	}
	c.cache[key] = entry
	c.mu.Unlock()
	return
}

func (c Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, exists := c.cache[key]
	if exists {
		return entry.val, true
	} else {
		return nil, false
	}
}

func (c Cache) reapLoop() {
	ticker := time.NewTicker(c.interval)
	defer ticker.Stop()

	for range ticker.C {
		for k, entry := range c.cache {
			if time.Since(entry.createdAt) > c.interval {
				c.mu.Lock()
				defer c.mu.Unlock()
				delete(c.cache, k)
			}
		}
	}
}