package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cacheInfo map[string]cacheEntry
	mu        *sync.Mutex // pointer because copies of Cache will share the same underlying mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	entries := make(map[string]cacheEntry)
	c := Cache{
		cacheInfo: entries,
		mu:        &sync.Mutex{},
	}
	go c.reapLoop(interval)
	return c
}

func (c *Cache) Add(key string, val []byte) {
	// adds a new entry to the cache
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cacheInfo[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	// gets an entry from the cache, returns the value and true if found,
	c.mu.Lock()
	defer c.mu.Unlock()

	if entry, ok := c.cacheInfo[key]; ok {
		return entry.val, true
	}
	return nil, false
}

func (c *Cache) reapLoop(interval time.Duration) {
	// called when creating a cache with NewCache()
	// each time the configured interval passes, removes any entries that are older than the interval

	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.mu.Lock()
		for key, entry := range c.cacheInfo {
			if time.Since(entry.createdAt) > interval {
				delete(c.cacheInfo, key)
			}
		}
		c.mu.Unlock()
	}
}
