package util

import (
	"sync"
	"time"
)

type cacheEntry struct {
	value     interface{}
	expiresAt time.Time
}

type MemoryCache struct {
	mu    sync.RWMutex
	items sync.Map
}

var defaultCache = &MemoryCache{}

func GetCache() *MemoryCache {
	return defaultCache
}

func (c *MemoryCache) Set(key string, value interface{}, ttl time.Duration) {
	c.items.Store(key, cacheEntry{
		value:     value,
		expiresAt: time.Now().Add(ttl),
	})
}

func (c *MemoryCache) Get(key string) (interface{}, bool) {
	raw, ok := c.items.Load(key)
	if !ok {
		return nil, false
	}
	entry := raw.(cacheEntry)
	if time.Now().After(entry.expiresAt) {
		c.items.Delete(key)
		return nil, false
	}
	return entry.value, true
}

func (c *MemoryCache) Delete(key string) {
	c.items.Delete(key)
}

func (c *MemoryCache) Purge() {
	c.items.Range(func(k, v interface{}) bool {
		entry := v.(cacheEntry)
		if time.Now().After(entry.expiresAt) {
			c.items.Delete(k)
		}
		return true
	})
}
