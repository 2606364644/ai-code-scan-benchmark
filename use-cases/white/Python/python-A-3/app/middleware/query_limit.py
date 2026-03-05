

import logging
import time
from collections import defaultdict
from functools import wraps
from typing import Callable, Dict, Tuple

from flask import request, jsonify

logger = logging.getLogger(__name__)

_MAX_GROUP_BY_COLUMNS = 5
_MAX_METRICS = 10
_MAX_LIMIT = 10000
_MIN_DATE_RANGE_DAYS = 1
_MAX_DATE_RANGE_DAYS = 365

_RATE_LIMIT_WINDOW_SECONDS = 60
_RATE_LIMIT_MAX_REQUESTS = 30

_request_counts: Dict[str, list] = defaultdict(list)

def _check_rate_limit(user_id: str) -> bool:
    now = time.time()
    window_start = now - _RATE_LIMIT_WINDOW_SECONDS
    timestamps = _request_counts[user_id]

    _request_counts[user_id] = [t for t in timestamps if t > window_start]

    if len(_request_counts[user_id]) >= _RATE_LIMIT_MAX_REQUESTS:
        return False

    _request_counts[user_id].append(now)
    return True

def _validate_query_complexity(data: dict) -> Tuple[bool, str]:
    group_by = data.get("group_by_columns", [])
    if isinstance(group_by, list) and len(group_by) > _MAX_GROUP_BY_COLUMNS:
        return False, f"GROUP BY 列数量不能超过 {_MAX_GROUP_BY_COLUMNS} 个"

    metrics = data.get("metrics", [])
    if isinstance(metrics, list) and len(metrics) > _MAX_METRICS:
        return False, f"聚合指标数量不能超过 {_MAX_METRICS} 个"

    limit = data.get("limit")
    if limit is not None:
        try:
            if int(limit) > _MAX_LIMIT:
                return False, f"limit 不能超过 {_MAX_LIMIT}"
            if int(limit) <= 0:
                return False, "limit 必须为正整数"
        except (TypeError, ValueError):
            return False, "limit 必须为整数"

    return True, ""

def limit_query_complexity(fn: Callable):
    @wraps(fn)
    def wrapper(*args, **kwargs):
        user_id = request.headers.get("X-User-ID", "anonymous").strip()

        if not _check_rate_limit(user_id):
            logger.warning("查询速率超限: user_id=%s", user_id)
            return jsonify({
                "code": 429,
                "message": f"查询频率过高，每分钟最多 {_RATE_LIMIT_MAX_REQUESTS} 次",
            }), 429

        data = request.get_json(silent=True) or {}
        is_valid, error_msg = _validate_query_complexity(data)
        if not is_valid:
            logger.info("查询复杂度校验失败: user_id=%s, reason=%s", user_id, error_msg)
            return jsonify({"code": 400, "message": error_msg}), 400

        return fn(*args, **kwargs)
    return wrapper

def enforce_max_limit(fn: Callable):
    @wraps(fn)
    def wrapper(*args, **kwargs):
        data = request.get_json(silent=True) or {}
        raw_limit = data.get("limit", 1000)
        try:
            capped = min(int(raw_limit), _MAX_LIMIT)
        except (TypeError, ValueError):
            capped = 1000
        data["limit"] = capped
        return fn(*args, **kwargs)
    return wrapper
