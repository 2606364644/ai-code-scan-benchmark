

import time
import threading
import logging
from collections import defaultdict, deque
from functools import wraps
from typing import Callable, Dict, Deque

from flask import request, jsonify, g

logger = logging.getLogger(__name__)

MAX_CONCURRENT_JOBS_PER_USER = 5

RATE_LIMIT_PER_MINUTE = 20

MAX_GLOBAL_QUEUE_DEPTH = 200

class RateLimitExceeded(Exception):
    pass

class QueueDepthExceeded(Exception):
    pass

class JobQueueState:
    

    def __init__(self):
        self._lock = threading.Lock()

        self._user_active: Dict[str, int] = defaultdict(int)

        self._user_timestamps: Dict[str, Deque[float]] = defaultdict(deque)

        self._global_depth: int = 0

    def _cleanup_timestamps(self, user_id: str, now: float):
        
        window = self._user_timestamps[user_id]
        cutoff = now - 60.0
        while window and window[0] < cutoff:
            window.popleft()

    def check_and_acquire(self, user_id: str):
        now = time.time()
        with self._lock:
            self._cleanup_timestamps(user_id, now)

            if self._user_timestamps[user_id].__len__() >= RATE_LIMIT_PER_MINUTE:
                raise RateLimitExceeded(
                    f"提交过于频繁，每分钟最多 {RATE_LIMIT_PER_MINUTE} 次"
                )

            if self._user_active[user_id] >= MAX_CONCURRENT_JOBS_PER_USER:
                raise RateLimitExceeded(
                    f"并发任务过多，最多 {MAX_CONCURRENT_JOBS_PER_USER} 个"
                )

            if self._global_depth >= MAX_GLOBAL_QUEUE_DEPTH:
                raise QueueDepthExceeded("服务队列已满，请稍后重试")

            self._user_timestamps[user_id].append(now)
            self._user_active[user_id] += 1
            self._global_depth += 1

    def release(self, user_id: str):
        
        with self._lock:
            if self._user_active[user_id] > 0:
                self._user_active[user_id] -= 1
            if self._global_depth > 0:
                self._global_depth -= 1

    def get_stats(self) -> dict:
        with self._lock:
            return {
                "global_depth": self._global_depth,
                "active_users": sum(1 for v in self._user_active.values() if v > 0),
            }

_queue_state = JobQueueState()

def get_queue_state() -> JobQueueState:
    return _queue_state

def require_queue_capacity(fn: Callable) -> Callable:
    @wraps(fn)
    def wrapper(*args, **kwargs):
        user_id = getattr(g, "user_id", None) or request.headers.get("X-User-ID", "").strip()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401

        try:
            _queue_state.check_and_acquire(user_id)
        except RateLimitExceeded as e:
            return jsonify({"code": 429, "message": str(e)}), 429
        except QueueDepthExceeded as e:
            return jsonify({"code": 503, "message": str(e)}), 503

        g.queue_user_id = user_id
        try:
            return fn(*args, **kwargs)
        finally:

            pass

    return wrapper
