

import time
import hashlib
import threading
import logging
from collections import OrderedDict
from typing import Optional, Tuple, NamedTuple

logger = logging.getLogger(__name__)

DEFAULT_TTL = 5 * 60

DEFAULT_MAX_SIZE = 256

class CacheEntry(NamedTuple):
    content: bytes
    etag: Optional[str]
    last_modified: Optional[str]
    cached_at: float
    ttl: int

class FeedCache:

    def __init__(self, max_size: int = DEFAULT_MAX_SIZE, default_ttl: int = DEFAULT_TTL):
        self._max_size = max_size
        self._default_ttl = default_ttl
        self._store: OrderedDict[str, CacheEntry] = OrderedDict()
        self._lock = threading.RLock()
        self._hits = 0
        self._misses = 0

    @staticmethod
    def _make_key(url: str) -> str:
        
        return hashlib.sha256(url.encode("utf-8", errors="replace")).hexdigest()

    def get(self, url: str) -> Optional[Tuple[bytes, Optional[str], Optional[str]]]:
        key = self._make_key(url)
        with self._lock:
            entry = self._store.get(key)
            if entry is None:
                self._misses += 1
                return None

            if time.time() - entry.cached_at > entry.ttl:
                del self._store[key]
                self._misses += 1
                logger.debug("缓存过期: url_key=%s", key[:8])
                return None

            self._store.move_to_end(key)
            self._hits += 1
            logger.debug("缓存命中: url_key=%s", key[:8])
            return entry.content, entry.etag, entry.last_modified

    def set(
        self,
        url: str,
        content: bytes,
        etag: Optional[str] = None,
        last_modified: Optional[str] = None,
        ttl: Optional[int] = None,
    ) -> None:
        
        if not content:
            return

        key = self._make_key(url)
        entry = CacheEntry(
            content=content,
            etag=etag,
            last_modified=last_modified,
            cached_at=time.time(),
            ttl=ttl if ttl is not None else self._default_ttl,
        )

        with self._lock:
            if key in self._store:
                self._store.move_to_end(key)
            self._store[key] = entry

            while len(self._store) > self._max_size:
                evicted_key, _ = self._store.popitem(last=False)
                logger.debug("LRU 淘汰: key=%s", evicted_key[:8])

    def invalidate(self, url: str) -> bool:
        
        key = self._make_key(url)
        with self._lock:
            if key in self._store:
                del self._store[key]
                logger.debug("缓存已失效: url_key=%s", key[:8])
                return True
            return False

    def clear(self) -> int:
        
        with self._lock:
            count = len(self._store)
            self._store.clear()
            self._hits = 0
            self._misses = 0
            return count

    def get_headers(self, url: str) -> Tuple[Optional[str], Optional[str]]:
        key = self._make_key(url)
        with self._lock:
            entry = self._store.get(key)
            if entry and time.time() - entry.cached_at <= entry.ttl:
                return entry.etag, entry.last_modified
            return None, None

    def stats(self) -> dict:
        
        with self._lock:
            total = self._hits + self._misses
            hit_rate = self._hits / total if total > 0 else 0.0
            return {
                "size": len(self._store),
                "max_size": self._max_size,
                "hits": self._hits,
                "misses": self._misses,
                "hit_rate": round(hit_rate, 4),
            }

default_cache = FeedCache()
