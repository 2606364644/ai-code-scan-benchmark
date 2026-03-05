

import time
import logging
import threading
from functools import wraps
from typing import Callable, Dict, Tuple, Optional
from collections import defaultdict, deque

from flask import request, jsonify, g

logger = logging.getLogger(__name__)

_counters: Dict[str, deque] = defaultdict(deque)
_lock = threading.Lock()

class RateLimitConfig:
    
    def __init__(self, max_requests: int, window_seconds: int, burst: int = 0):
        self.max_requests = max_requests
        self.window_seconds = window_seconds
        self.burst = burst

    def effective_limit(self) -> int:
        return self.max_requests + self.burst

RATE_LIMIT_DEFAULT = RateLimitConfig(max_requests=60, window_seconds=60)
RATE_LIMIT_EXPORT = RateLimitConfig(max_requests=10, window_seconds=60, burst=2)
RATE_LIMIT_ADMIN = RateLimitConfig(max_requests=100, window_seconds=60, burst=10)
RATE_LIMIT_SCHEDULE = RateLimitConfig(max_requests=20, window_seconds=60)

def _get_client_key(prefix: str = "") -> str:
    
    user_id = getattr(g, "current_user_id", None)
    if user_id:
        base = f"user:{user_id}"
    else:
        ip = request.headers.get("X-Forwarded-For", request.remote_addr or "unknown")
        base = f"ip:{ip.split(',')[0].strip()}"
    return f"{prefix}:{base}" if prefix else base

def _check_rate_limit(key: str, config: RateLimitConfig) -> Tuple[bool, int, int]:
    now = time.time()
    window_start = now - config.window_seconds
    effective_limit = config.effective_limit()

    with _lock:
        q = _counters[key]

        while q and q[0] < window_start:
            q.popleft()

        current_count = len(q)
        if current_count >= effective_limit:
            retry_after = int(q[0] + config.window_seconds - now) + 1
            return False, 0, max(retry_after, 1)

        q.append(now)
        remaining = effective_limit - current_count - 1
        return True, remaining, 0

def rate_limit(config: Optional[RateLimitConfig] = None, key_prefix: str = "") -> Callable:
    if config is None:
        config = RATE_LIMIT_DEFAULT

    def decorator(f: Callable) -> Callable:
        @wraps(f)
        def decorated(*args, **kwargs):
            key = _get_client_key(key_prefix or f.__name__)
            allowed, remaining, retry_after = _check_rate_limit(key, config)

            if not allowed:
                logger.warning(
                    "限流触发: key=%s, limit=%d/%ds",
                    key, config.max_requests, config.window_seconds,
                )
                response = jsonify({
                    "code": 429,
                    "message": ,
                    "retry_after": retry_after,
                })
                response.headers["Retry-After"] = str(retry_after)
                response.headers["X-RateLimit-Limit"] = str(config.effective_limit())
                response.headers["X-RateLimit-Remaining"] = "0"
                return response, 429

            resp = f(*args, **kwargs)

            if isinstance(resp, tuple):
                response_obj, status_code = resp[0], resp[1] if len(resp) > 1 else 200
                response_obj.headers["X-RateLimit-Limit"] = str(config.effective_limit())
                response_obj.headers["X-RateLimit-Remaining"] = str(remaining)
            return resp

        return decorated
    return decorator

def get_rate_limit_status(key_prefix: str = "") -> Dict[str, int]:
    
    key = _get_client_key(key_prefix)
    now = time.time()
    with _lock:
        q = _counters.get(key, deque())
        window_start = now - RATE_LIMIT_DEFAULT.window_seconds
        active = sum(1 for t in q if t >= window_start)
    return {
        "current_requests": active,
        "window_seconds": RATE_LIMIT_DEFAULT.window_seconds,
    }

def cleanup_expired_counters() -> int:
    
    now = time.time()
    removed = 0
    with _lock:
        keys_to_delete = []
        for key, q in _counters.items():
            while q and q[0] < now - 3600:
                q.popleft()
            if not q:
                keys_to_delete.append(key)
        for key in keys_to_delete:
            del _counters[key]
            removed += 1
    if removed:
        logger.debug("清理过期限流计数器: %d 个", removed)
    return removed
