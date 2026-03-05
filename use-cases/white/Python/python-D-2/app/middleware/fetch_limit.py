

import time
import threading
import logging
import hashlib
from typing import Tuple, Dict
from functools import wraps
from flask import request, jsonify

logger = logging.getLogger(__name__)

DEFAULT_MIN_INTERVAL_SECONDS = 60

MAX_MANUAL_TRIGGERS_PER_MINUTE = 10

_last_fetch_times: Dict[str, float] = {}
_fetch_lock = threading.RLock()

_ip_trigger_counts: Dict[str, Tuple[int, float]] = {}
_ip_lock = threading.RLock()

def _url_key(url: str) -> str:
    
    return hashlib.sha256(url.encode("utf-8", errors="replace")).hexdigest()[:32]

def check_fetch_allowed(url: str, min_interval: int = DEFAULT_MIN_INTERVAL_SECONDS) -> Tuple[bool, str]:
    key = _url_key(url)
    with _fetch_lock:
        last_time = _last_fetch_times.get(key)
        if last_time is not None:
            elapsed = time.time() - last_time
            if elapsed < min_interval:
                remaining = int(min_interval - elapsed)
                return False, f"抓取过于频繁，请 {remaining} 秒后再试"
    return True, ""

def record_fetch(url: str) -> None:
    
    key = _url_key(url)
    with _fetch_lock:
        _last_fetch_times[key] = time.time()

def check_ip_rate_limit(ip: str) -> Tuple[bool, str]:
    now = time.time()
    with _ip_lock:
        count, window_start = _ip_trigger_counts.get(ip, (0, now))
        if now - window_start > 60:

            _ip_trigger_counts[ip] = (1, now)
            return True, ""
        if count >= MAX_MANUAL_TRIGGERS_PER_MINUTE:
            return False, f"触发次数过多，每分钟最多 {MAX_MANUAL_TRIGGERS_PER_MINUTE} 次"
        _ip_trigger_counts[ip] = (count + 1, window_start)
    return True, ""

def require_fetch_cooldown(min_interval: int = DEFAULT_MIN_INTERVAL_SECONDS):
    def decorator(f):
        @wraps(f)
        def wrapper(*args, **kwargs):

            client_ip = request.remote_addr or "unknown"
            ip_ok, ip_msg = check_ip_rate_limit(client_ip)
            if not ip_ok:
                return jsonify({"code": 429, "message": ip_msg}), 429

            data = request.get_json(silent=True) or {}
            url = data.get("url", "") or request.args.get("url", "")
            if url:
                allowed, reason = check_fetch_allowed(url, min_interval)
                if not allowed:
                    logger.info("抓取被限速: url_hash=%s, reason=%s", _url_key(url), reason)
                    return jsonify({"code": 429, "message": reason}), 429

            response = f(*args, **kwargs)

            if url and isinstance(response, tuple) and response[1] == 200:
                record_fetch(url)
            elif url and not isinstance(response, tuple):
                record_fetch(url)

            return response
        return wrapper
    return decorator

def get_fetch_status(url: str) -> Dict:
    
    key = _url_key(url)
    with _fetch_lock:
        last_time = _last_fetch_times.get(key)
    if last_time is None:
        return {"last_fetched": None, "can_fetch": True, "wait_seconds": 0}
    elapsed = time.time() - last_time
    wait = max(0, DEFAULT_MIN_INTERVAL_SECONDS - elapsed)
    return {
        "last_fetched": last_time,
        "can_fetch": wait == 0,
        "wait_seconds": int(wait),
    }
