package client

import (
	"fmt"
	"sync"
	"time"
)

type CacheEntry struct {
	Key       string
	Value     interface{}
	CreatedAt time.Time
	ExpiresAt time.Time
}

type CacheClient struct {
	mu      sync.RWMutex
	entries map[string]*CacheEntry
}

func NewCacheClient() *CacheClient {
	return &CacheClient{
		entries: make(map[string]*CacheEntry),
	}
}

func (c *CacheClient) Get(key string) (interface{}, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.ExpiresAt) {
		return nil, false
	}
	return entry.Value, true
}

func (c *CacheClient) Set(key string, value interface{}, ttlSeconds int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = &CacheEntry{
		Key:       key,
		Value:     value,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(time.Duration(ttlSeconds) * time.Second),
	}
}

func (c *CacheClient) Delete(key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if _, ok := c.entries[key]; !ok {
		return fmt.Errorf("key not found: %s", key)
	}
	delete(c.entries, key)
	return nil
}
