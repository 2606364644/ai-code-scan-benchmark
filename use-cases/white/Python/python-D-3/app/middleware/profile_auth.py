

import logging
from functools import wraps
from flask import request, jsonify, g

logger = logging.getLogger(__name__)

ADMIN_ROLES = {"admin", "super_admin"}

def _parse_auth_header() -> dict:
    
    user_id = request.headers.get("X-User-ID", "").strip()
    role = request.headers.get("X-User-Role", "user").strip().lower()
    return {"user_id": user_id, "role": role}

def require_profile_owner(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        auth = _parse_auth_header()
        caller_id = auth["user_id"]
        caller_role = auth["role"]

        if not caller_id:
            return jsonify({"code": 401, "message": }), 401

        target_user_id = kwargs.get("user_id") or request.view_args.get("user_id", "")

        if caller_role in ADMIN_ROLES:
            logger.debug("管理员操作: caller=%s, target=%s", caller_id, target_user_id)
            g.caller_id = caller_id
            g.caller_role = caller_role
            return f(*args, **kwargs)

        if caller_id != target_user_id:
            logger.warning(
                "权限不足: caller=%s 尝试操作 target=%s",
                caller_id, target_user_id,
            )
            return jsonify({"code": 403, "message": }), 403

        g.caller_id = caller_id
        g.caller_role = caller_role
        return f(*args, **kwargs)

    return decorated

def require_authenticated(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        auth = _parse_auth_header()
        caller_id = auth["user_id"]

        if not caller_id:
            return jsonify({"code": 401, "message": }), 401

        g.caller_id = caller_id
        g.caller_role = auth["role"]
        return f(*args, **kwargs)

    return decorated

def rate_limit_check(max_per_minute: int = 10):
    _counters: dict = {}

    def decorator(f):
        @wraps(f)
        def decorated(*args, **kwargs):
            import time
            caller_id = request.headers.get("X-User-ID", "anonymous")
            now = int(time.time() // 60)
            key = f"{caller_id}:{now}"
            _counters[key] = _counters.get(key, 0) + 1

            expired = [k for k in list(_counters.keys()) if int(k.split(":")[1]) < now - 1]
            for k in expired:
                _counters.pop(k, None)
            if _counters[key] > max_per_minute:
                return jsonify({"code": 429, "message": }), 429
            return f(*args, **kwargs)
        return decorated
    return decorator
