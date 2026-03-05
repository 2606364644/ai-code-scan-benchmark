

import asyncio
import hashlib
import json
import logging
import time
from typing import Any, Dict, Optional

logger = logging.getLogger(__name__)

DEFAULT_TTL = 300

MAX_CACHE_SIZE = 512

CACHE_KEY_PREFIX = "tpl_render:"

class CacheEntry:
    

    def __init__(self, value: Any, ttl: int = DEFAULT_TTL):
        self.value = value
        self.created_at = time.monotonic()
        self.ttl = ttl
        self.hit_count = 0

    def is_expired(self) -> bool:
        return time.monotonic() - self.created_at > self.ttl

    def touch(self) -> None:
        self.hit_count += 1

class CacheService:
    

    def __init__(self, render_service, ttl: int = DEFAULT_TTL):
        self._render_service = render_service
        self._ttl = ttl
        self._store: Dict[str, CacheEntry] = {}
        self._lock = asyncio.Lock()

    def _make_cache_key(self, template_id: str, variables: Dict[str, Any]) -> str:
        
        payload = json.dumps({"tid": template_id, "vars": variables}, sort_keys=True)
        digest = hashlib.sha256(payload.encode()).hexdigest()[:16]
        return f"{CACHE_KEY_PREFIX}{template_id}:{digest}"

    async def get_cache(self, cache_key: str) -> Optional[Any]:
        
        async with self._lock:
            entry = self._store.get(cache_key)
            if entry is None:
                return None
            if entry.is_expired():
                del self._store[cache_key]
                logger.debug("缓存已过期，已清除: key=%s", cache_key)
                return None
            entry.touch()
            return entry.value

    async def set_cache(self, cache_key: str, value: Any, ttl: Optional[int] = None) -> None:
        
        async with self._lock:

            if len(self._store) >= MAX_CACHE_SIZE:
                self._evict_expired()
                if len(self._store) >= MAX_CACHE_SIZE:
                    self._evict_oldest()

            effective_ttl = ttl if ttl is not None else self._ttl
            self._store[cache_key] = CacheEntry(value, effective_ttl)
            logger.debug("缓存已写入: key=%s, ttl=%ds", cache_key, effective_ttl)

    def _evict_expired(self) -> int:
        
        expired = [k for k, e in self._store.items() if e.is_expired()]
        for k in expired:
            del self._store[k]
        return len(expired)

    def _evict_oldest(self) -> None:
        
        if not self._store:
            return
        oldest_key = min(self._store, key=lambda k: self._store[k].created_at)
        del self._store[oldest_key]

    async def get_or_render(
        self,
        template_id: str,
        variables: Dict[str, Any],
        ttl: Optional[int] = None,
    ) -> Any:
        cache_key = self._make_cache_key(template_id, variables)

        cached = await self.get_cache(cache_key)
        if cached is not None:
            logger.debug("缓存命中: template_id=%s", template_id)
            return cached

        content = await self.render_and_cache(template_id, variables, cache_key, ttl)
        return content

    async def render_and_cache(
        self,
        template_id: str,
        variables: Dict[str, Any],
        cache_key: Optional[str] = None,
        ttl: Optional[int] = None,
    ) -> Any:
        
        if cache_key is None:
            cache_key = self._make_cache_key(template_id, variables)

        loop = asyncio.get_event_loop()
        content = await loop.run_in_executor(
            None,
            lambda: self._render_service.render_by_template_id(template_id, variables),
        )

        await self.set_cache(cache_key, content, ttl)
        logger.info("模板已渲染并缓存: template_id=%s, cache_key=%s", template_id, cache_key)
        return content

    async def invalidate(self, template_id: str) -> int:
        
        prefix = f"{CACHE_KEY_PREFIX}{template_id}:"
        async with self._lock:
            keys_to_delete = [k for k in self._store if k.startswith(prefix)]
            for k in keys_to_delete:
                del self._store[k]
        logger.info("缓存已失效: template_id=%s, count=%d", template_id, len(keys_to_delete))
        return len(keys_to_delete)

    def get_stats(self) -> Dict[str, Any]:
        
        total = len(self._store)
        expired = sum(1 for e in self._store.values() if e.is_expired())
        total_hits = sum(e.hit_count for e in self._store.values())
        return {
            "total_entries": total,
            "expired_entries": expired,
            "active_entries": total - expired,
            "total_hits": total_hits,
            "max_size": MAX_CACHE_SIZE,
        }
