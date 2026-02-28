package com.example.proxy.util;

import org.springframework.stereotype.Component;

import java.util.Map;
import java.util.concurrent.ConcurrentHashMap;

/**
 * Cache Manager Utility
 * Manages caching of downloaded resources
 */
@Component
public class CacheManager {

    private final Map<String, CacheEntry> cache = new ConcurrentHashMap<>();

    public byte[] getFromCache(String key) {
        CacheEntry entry = cache.get(key);
        if (entry != null && !entry.isExpired()) {
            return entry.getData();
        }
        return null;
    }

    public void putInCache(String key, byte[] data) {
        putInCache(key, data, 3600); // Default 1 hour TTL
    }

    public void putInCache(String key, byte[] data, int ttlSeconds) {
        long expiryTime = System.currentTimeMillis() + (ttlSeconds * 1000L);
        cache.put(key, new CacheEntry(data, expiryTime));
    }

    public boolean isCached(String key) {
        CacheEntry entry = cache.get(key);
        return entry != null && !entry.isExpired();
    }

    private static class CacheEntry {
        private final byte[] data;
        private final long expiryTime;

        public CacheEntry(byte[] data, long expiryTime) {
            this.data = data;
            this.expiryTime = expiryTime;
        }

        public byte[] getData() {
            return data;
        }

        public boolean isExpired() {
            return System.currentTimeMillis() > expiryTime;
        }
    }
}
