

import time
import logging
from collections import defaultdict
from typing import Dict, Tuple
from functools import wraps
from flask import request, jsonify

logger = logging.getLogger(__name__)

DEFAULT_RATE_LIMIT_PER_MINUTE = 5

DEFAULT_RATE_LIMIT_PER_DAY = 50

DEFAULT_MAX_CONCURRENT_TASKS = 3

class ImportRateLimiter:
    

    def __init__(
        self,
        per_minute: int = DEFAULT_RATE_LIMIT_PER_MINUTE,
        per_day: int = DEFAULT_RATE_LIMIT_PER_DAY,
        max_concurrent: int = DEFAULT_MAX_CONCURRENT_TASKS,
    ):
        self.per_minute = per_minute
        self.per_day = per_day
        self.max_concurrent = max_concurrent

        self._minute_counters: Dict[str, list] = defaultdict(list)
        self._day_counters: Dict[str, list] = defaultdict(list)
        self._concurrent: Dict[str, int] = defaultdict(int)

    def _cleanup(self, user_id: str):
        
        now = time.time()
        self._minute_counters[user_id] = [
            ts for ts in self._minute_counters[user_id]
            if now - ts < 60
        ]
        self._day_counters[user_id] = [
            ts for ts in self._day_counters[user_id]
            if now - ts < 86400
        ]

    def check(self, user_id: str) -> Tuple[bool, str]:
        self._cleanup(user_id)

        minute_count = len(self._minute_counters[user_id])
        if minute_count >= self.per_minute:
            logger.warning("用户导入频率超限（分钟）: user_id=%s, count=%d", user_id, minute_count)
            return False, f"每分钟最多导入 {self.per_minute} 次，请稍后再试"

        day_count = len(self._day_counters[user_id])
        if day_count >= self.per_day:
            logger.warning("用户导入频率超限（日）: user_id=%s, count=%d", user_id, day_count)
            return False, f"每天最多导入 {self.per_day} 次"

        concurrent = self._concurrent.get(user_id, 0)
        if concurrent >= self.max_concurrent:
            logger.warning("用户并发导入超限: user_id=%s, concurrent=%d", user_id, concurrent)
            return False, f"并发导入任务超过 {self.max_concurrent} 个，请等待完成"

        return True, ""

    def record(self, user_id: str):
        
        now = time.time()
        self._minute_counters[user_id].append(now)
        self._day_counters[user_id].append(now)

    def increment_concurrent(self, user_id: str):
        self._concurrent[user_id] = self._concurrent.get(user_id, 0) + 1

    def decrement_concurrent(self, user_id: str):
        current = self._concurrent.get(user_id, 0)
        self._concurrent[user_id] = max(0, current - 1)

_global_limiter = ImportRateLimiter()

def import_rate_limit(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        user_id = request.headers.get("X-User-ID", "").strip()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401

        allowed, reason = _global_limiter.check(user_id)
        if not allowed:
            return jsonify({"code": 429, "message": reason}), 429

        _global_limiter.record(user_id)
        return f(*args, **kwargs)

    return decorated
