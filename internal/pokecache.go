package internal

import (
	"sync"
	"time"
)

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

type Cache struct {
	entries map[string]cacheEntry
	mux     *sync.Mutex
}

const seconToclean = 7 * time.Second

var cache *Cache = nil

func reapLoop() {
	ticker := time.NewTicker(seconToclean)
	go func() {
		for {
			<-ticker.C
			now := time.Now()
			for key, entry := range cache.entries {
				cache.mux.Lock()
				if now.Sub(entry.createdAt) > seconToclean {
					delete(cache.entries, key)
				}
				cache.mux.Unlock()
			}
		}
	}()
}

func NewCache() *Cache {
	if cache != nil {
		return cache
	}
	cache = &Cache{
		entries: make(map[string]cacheEntry),
		mux:     &sync.Mutex{},
	}
	reapLoop()
	return cache
}
func (c *Cache) Add(key string, val []byte) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.entries[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}
func (c *Cache) Get(key string) ([]byte, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	entry, exists := c.entries[key]
	if !exists {
		return nil, false
	}
	return entry.val, true
}
