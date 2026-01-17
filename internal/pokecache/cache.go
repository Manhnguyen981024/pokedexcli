package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	DataEntry map[string]cacheEntry
	mu        *sync.Mutex
}

type cacheEntry struct {
	createAt time.Time
	val      []byte
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		DataEntry: map[string]cacheEntry{},
		mu:        &sync.Mutex{},
	}
	go cache.reapLoop(interval)
	return cache
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	newCache := cacheEntry{
		createAt: time.Now().UTC(),
		val:      val,
	}
	c.DataEntry[key] = newCache
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	v, ok := c.DataEntry[key]
	return v.val, ok
}

func (c *Cache) reapLoop(interval time.Duration) {
	ticker := time.NewTicker(interval)
	for range ticker.C {
		c.reap(time.Now().UTC(), interval)
	}
}

func (c *Cache) reap(now time.Time, last time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	for k, v := range c.DataEntry {
		if v.createAt.Before(now.Add(-last)) {
			delete(c.DataEntry, k)
		}
	}
}
