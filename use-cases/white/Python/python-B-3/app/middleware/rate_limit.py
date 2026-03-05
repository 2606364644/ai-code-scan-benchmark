

import time
import logging
import functools
from collections import defaultdict, deque
from threading import Lock
from flask import request, jsonify, g

logger = logging.getLogger(__name__)

_DEFAULT_WINDOW_SECONDS = 60
_DEFAULT_MAX_REQUESTS = 30
_DEFAULT_BURST_MAX = 5
_BURST_WINDOW = 10

class SlidingWindowRateLimiter:
    

    def __init__(self, window_seconds: int, max_requests: int):
        self._window = window_seconds
        self._max = max_requests
        self._counters: dict = defaultdict(deque)
        self._lock = Lock()

    def is_allowed(self, key: str) -> tuple:
        now = time.time()
        window_start = now - self._window

        with self._lock:
            dq = self._counters[key]

            while dq and dq[0] < window_start:
                dq.popleft()

            current_count = len(dq)
            if current_count >= self._max:
                reset_at = dq[0] + self._window if dq else now + self._window
                return False, 0, reset_at

            dq.append(now)
            remaining = self._max - current_count - 1
            return True, remaining, now + self._window

_operator_limiter = SlidingWindowRateLimiter(_DEFAULT_WINDOW_SECONDS, _DEFAULT_MAX_REQUESTS)
_burst_limiter = SlidingWindowRateLimiter(_BURST_WINDOW, _DEFAULT_BURST_MAX)

def rate_limit(window_seconds: int = _DEFAULT_WINDOW_SECONDS, max_requests: int = _DEFAULT_MAX_REQUESTS):
    limiter = SlidingWindowRateLimiter(window_seconds, max_requests)

    def decorator(f):
        @functools.wraps(f)
        def decorated(*args, **kwargs):
            operator_id = (
                getattr(g, "operator_id", None)
                or request.headers.get("X-Operator-ID", "anonymous").strip()
            )

            allowed, remaining, reset_at = limiter.is_allowed(operator_id)
            if not allowed:
                logger.warning(
                    "频率限制触发: operator_id=%s, path=%s",
                    operator_id,
                    request.path,
                )
                return jsonify({
                    "code": 429,
                    "message": f"请求过于频繁，{window_seconds}s 内最多 {max_requests} 次",
                    "retry_after": int(reset_at - time.time()) + 1,
                }), 429

            return f(*args, **kwargs)
        return decorated
    return decorator

def check_global_rate_limit() -> tuple:
    operator_id = request.headers.get("X-Operator-ID", "").strip() or "anonymous"

    allowed, remaining, reset_at = _operator_limiter.is_allowed(operator_id)
    if not allowed:
        resp = jsonify({
            "code": 429,
            "message": ,
            "retry_after": int(reset_at - time.time()) + 1,
        })
        return False, (resp, 429)

    burst_ok, _, burst_reset = _burst_limiter.is_allowed(operator_id)
    if not burst_ok:
        resp = jsonify({
            "code": 429,
            "message": f"短时突发请求超限，{_BURST_WINDOW}s 内最多 {_DEFAULT_BURST_MAX} 次",
            "retry_after": int(burst_reset - time.time()) + 1,
        })
        return False, (resp, 429)

    return True, None

def register_rate_limit_middleware(app) -> None:
    
    @app.before_request
    def global_rate_limit_check():
        if not request.path.startswith("/api/internal/"):
            return None
        allowed, err_resp = check_global_rate_limit()
        if not allowed:
            return err_resp
        return None
