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
	records map[string]cacheEntry
	mu      *sync.Mutex
}

func (c *Cache) deleteEntries(interval time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for key, entry := range c.records {
		if time.Since(entry.createdAt) > interval {
			delete(c.records, key)
		}
	}
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for range ticker.C {
		c.deleteEntries(interval)
	}
}

func NewCache(interval time.Duration) Cache {
	newCache := Cache{
		records: map[string]cacheEntry{},
		mu:      &sync.Mutex{},
	}

	go newCache.reapLoop(interval)

	return newCache
}

func (c *Cache) Add(key string, value []byte) error {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.records[key] = cacheEntry{
		createdAt: time.Now(),
		val:       value,
	}

	return nil
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	var record []byte

	entry, ok := c.records[key]
	if !ok {
		return nil, ok
	}

	record = entry.val

	return record, true
}
