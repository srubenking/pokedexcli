package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	cache map[string]cacheEntry // the string here will be the URL
	mu    *sync.Mutex           // pointer because copies of Cache will share the same underlying mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte // the val here will be the marshalled JSON response to the URL
}

func NewCache(interval time.Duration) Cache {
	c := Cache{
		cache: make(map[string]cacheEntry),
		mu:    &sync.Mutex{},
	}

	go c.reapLoop(interval)

	return c
}

func (c *Cache) Add(key string, value []byte) {
	// adds a new entry to the cache
	c.mu.Lock()
	defer c.mu.Unlock()

	c.cache[key] = cacheEntry{
		createdAt: time.Now().UTC(),
		val:       value,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	// gets an entry from the cache, returns the value and true if found,
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.cache[key]
	return entry.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	// called when creating a cache with NewCache()
	// each time the configured interval passes, removes any entries that are older than the interval

	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.mu.Lock()
		for key, entry := range c.cache {
			if time.Since(entry.createdAt) > interval {
				delete(c.cache, key)
			}
		}
		c.mu.Unlock()
	}
}
