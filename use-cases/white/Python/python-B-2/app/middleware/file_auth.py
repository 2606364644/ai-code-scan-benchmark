

import logging
from functools import wraps
from typing import Callable, Optional, Set

from flask import request, jsonify, g

logger = logging.getLogger(__name__)

ACTION_READ = "read"
ACTION_WRITE = "write"
ACTION_DELETE = "delete"
ACTION_CONVERT = "convert"

VALID_ACTIONS: Set[str] = {ACTION_READ, ACTION_WRITE, ACTION_DELETE, ACTION_CONVERT}

ROLE_PERMISSIONS = {
    "admin":    {ACTION_READ, ACTION_WRITE, ACTION_DELETE, ACTION_CONVERT},
    "operator": {ACTION_READ, ACTION_WRITE, ACTION_CONVERT},
    "viewer":   {ACTION_READ},
}

def _get_user_role(user_id: str) -> str:

    role = request.headers.get("X-User-Role", "viewer").strip().lower()
    if role not in ROLE_PERMISSIONS:
        return "viewer"
    return role

def _has_permission(user_id: str, action: str) -> bool:
    
    role = _get_user_role(user_id)
    allowed = ROLE_PERMISSIONS.get(role, set())
    return action in allowed

def require_file_permission(action: str) -> Callable:
    if action not in VALID_ACTIONS:
        raise ValueError(f"无效的操作类型: {action!r}")

    def decorator(fn: Callable) -> Callable:
        @wraps(fn)
        def wrapper(*args, **kwargs):
            user_id = request.headers.get("X-User-ID", "").strip()
            if not user_id:
                return jsonify({"code": 401, "message": }), 401

            if not _has_permission(user_id, action):
                logger.warning(
                    "权限拒绝: user_id=%s, action=%s, path=%s",
                    user_id, action, request.path,
                )
                return jsonify({"code": 403, "message": }), 403

            g.user_id = user_id
            g.user_role = _get_user_role(user_id)
            return fn(*args, **kwargs)

        return wrapper
    return decorator

def check_resource_ownership(resource_owner_id: str, user_id: str) -> bool:
    if not user_id:
        return False
    role = _get_user_role(user_id)
    if role == "admin":
        return True
    return resource_owner_id == user_id
