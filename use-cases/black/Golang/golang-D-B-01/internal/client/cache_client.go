package client

import (
	"fmt"
	"sync"
	"time"

	"cdnproxy01d/internal/model"
)

type CacheClient struct {
	mu      sync.RWMutex
	entries map[string]*model.CacheEntry
}

func NewCacheClient() *CacheClient {
	return &CacheClient{
		entries: make(map[string]*model.CacheEntry),
	}
}

func (c *CacheClient) Get(key string) (*model.CacheEntry, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	entry, ok := c.entries[key]
	if !ok {
		return nil, false
	}
	if time.Now().After(entry.ExpiresAt) {
		return nil, false
	}
	return entry, true
}

func (c *CacheClient) Set(key string, data []byte, ttlSeconds int) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.entries[key] = &model.CacheEntry{
		Key:       key,
		Data:      data,
		Size:      len(data),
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

func (c *CacheClient) Flush() int {
	c.mu.Lock()
	defer c.mu.Unlock()
	count := len(c.entries)
	c.entries = make(map[string]*model.CacheEntry)
	return count
}

func (c *CacheClient) Stats() map[string]interface{} {
	c.mu.RLock()
	defer c.mu.RUnlock()
	totalSize := 0
	for _, e := range c.entries {
		totalSize += e.Size
	}
	return map[string]interface{}{
		"count":      len(c.entries),
		"total_size": totalSize,
	}
}
