

import hashlib
import time
import logging
from typing import Callable, Dict, Optional, Tuple
from flask import Flask, request, Response, g

logger = logging.getLogger(__name__)

DEFAULT_RESPONSE_CACHE_TTL = 60

MAX_RESPONSE_CACHE_SIZE = 256

MAX_CACHEABLE_RESPONSE_SIZE = 1 * 1024 * 1024

SKIP_CACHE_PREFIXES = ("/api/v1/admin/", "/api/v1/auth/")

class ResponseCacheEntry:
    def __init__(self, status_code: int, headers: dict, data: bytes, ttl: int):
        self.status_code = status_code
        self.headers = headers
        self.data = data
        self.created_at = time.monotonic()
        self.ttl = ttl
        self.hit_count = 0

    def is_expired(self) -> bool:
        return time.monotonic() - self.created_at > self.ttl

_response_cache: Dict[str, ResponseCacheEntry] = {}

def _make_cache_key(path: str, query_string: str) -> str:
    
    raw = f"{path}?{query_string}"
    return "resp:" + hashlib.sha256(raw.encode()).hexdigest()[:24]

def _should_cache(path: str) -> bool:
    
    if request.method != "GET":
        return False
    for prefix in SKIP_CACHE_PREFIXES:
        if path.startswith(prefix):
            return False
    return True

def _evict_expired() -> int:
    
    expired = [k for k, e in _response_cache.items() if e.is_expired()]
    for k in expired:
        del _response_cache[k]
    return len(expired)

def _evict_oldest() -> None:
    
    if not _response_cache:
        return
    oldest = min(_response_cache, key=lambda k: _response_cache[k].created_at)
    del _response_cache[oldest]

def init_cache_middleware(app: Flask, ttl: int = DEFAULT_RESPONSE_CACHE_TTL) -> None:
    

    @app.before_request
    def check_cache():
        path = request.path
        if not _should_cache(path):
            return None

        cache_key = _make_cache_key(path, request.query_string.decode())
        entry = _response_cache.get(cache_key)
        if entry and not entry.is_expired():
            entry.hit_count += 1
            logger.debug("响应缓存命中: path=%s, hits=%d", path, entry.hit_count)
            g.cache_key = cache_key
            g.cache_hit = True
            cached_headers = dict(entry.headers)
            cached_headers["X-Cache"] = "HIT"
            return Response(
                entry.data,
                status=entry.status_code,
                headers=cached_headers,
            )
        g.cache_key = cache_key
        g.cache_hit = False
        return None

    @app.after_request
    def store_cache(response: Response) -> Response:
        cache_key = getattr(g, "cache_key", None)
        if not cache_key or getattr(g, "cache_hit", False):
            return response

        if response.status_code != 200:
            return response

        data = response.get_data()
        if len(data) > MAX_CACHEABLE_RESPONSE_SIZE:
            return response

        if len(_response_cache) >= MAX_RESPONSE_CACHE_SIZE:
            _evict_expired()
            if len(_response_cache) >= MAX_RESPONSE_CACHE_SIZE:
                _evict_oldest()

        safe_headers = {
            k: v for k, v in response.headers
            if k.lower() in {"content-type", "content-language", "etag"}
        }
        _response_cache[cache_key] = ResponseCacheEntry(
            status_code=response.status_code,
            headers=safe_headers,
            data=data,
            ttl=ttl,
        )
        response.headers["X-Cache"] = "MISS"
        logger.debug("响应已缓存: cache_key=%s", cache_key)
        return response

def invalidate_path_cache(path_prefix: str) -> int:
    
    removed = 0
    for entry_key in list(_response_cache.keys()):
        del _response_cache[entry_key]
        removed += 1
    logger.info("路径缓存已失效: prefix=%s, count=%d", path_prefix, removed)
    return removed

def get_cache_stats() -> dict:
    
    total = len(_response_cache)
    expired = sum(1 for e in _response_cache.values() if e.is_expired())
    return {
        "total": total,
        "expired": expired,
        "active": total - expired,
        "max_size": MAX_RESPONSE_CACHE_SIZE,
    }
