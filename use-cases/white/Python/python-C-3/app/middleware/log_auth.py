

import logging
from functools import wraps
from typing import Optional, Set
from flask import request, jsonify

logger = logging.getLogger(__name__)

ADMIN_ROLE = "admin"

OPS_ROLE = "ops"

READONLY_ROLE = "log-viewer"

ROLE_PERMISSIONS: dict = {
    ADMIN_ROLE:    {"view", "download", "search", "list", "delete"},
    OPS_ROLE:      {"view", "download", "search", "list"},
    READONLY_ROLE: {"view", "search", "list"},
}

def _get_operator(operator_id: str) -> Optional[object]:
    
    from app.repositories.user_repo import UserRepository
    try:
        return UserRepository().find_by_id(operator_id)
    except Exception:
        return None

def _has_permission(operator_id: str, required_permission: str) -> bool:
    
    user = _get_operator(operator_id)
    if not user:
        return False
    roles: Set[str] = set(getattr(user, "roles", []) or [])
    for role in roles:
        if required_permission in ROLE_PERMISSIONS.get(role, set()):
            return True
    return False

def require_log_permission(permission: str):
    def decorator(fn):
        @wraps(fn)
        def wrapper(*args, **kwargs):
            operator_id = request.headers.get("X-Operator-ID", "").strip()
            if not operator_id:
                return jsonify({"code": 401, "message": }), 401

            if not _has_permission(operator_id, permission):
                logger.warning(
                    "权限拒绝: operator=%s, required=%s, path=%s",
                    operator_id,
                    permission,
                    request.path,
                )
                return jsonify({
                    "code": 403,
                    "message": f"无 {permission!r} 权限",
                }), 403

            return fn(*args, **kwargs)
        return wrapper
    return decorator

def get_operator_id_from_request() -> str:
    
    raw = request.headers.get("X-Operator-ID", "")
    return raw.strip()[:128]
