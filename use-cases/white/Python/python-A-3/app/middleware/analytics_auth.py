

import logging
from functools import wraps
from typing import Set, Optional, Callable

from flask import request, jsonify
from sqlalchemy import text

logger = logging.getLogger(__name__)

_ROLE_DATASET_PERMISSIONS: dict = {
    "analyst": {"sales", "user_behavior", "inventory", "finance"},
    "sales_manager": {"sales", "user_behavior"},
    "inventory_manager": {"inventory"},
    "finance_manager": {"finance"},
    "viewer": {"sales"},
}

def _get_user_role(user_id: str) -> Optional[str]:
    role = request.headers.get("X-User-Role", "").strip()
    if not role:
        return None
    return role

def _get_allowed_datasets_for_role(role: str) -> Set[str]:
    
    return _ROLE_DATASET_PERMISSIONS.get(role, set())

def require_analytics_permission(dataset_param: str = "dataset"):
    def decorator(fn: Callable):
        @wraps(fn)
        def wrapper(*args, **kwargs):
            user_id = request.headers.get("X-User-ID", "").strip()
            if not user_id:
                return jsonify({"code": 401, "message": }), 401

            role = _get_user_role(user_id)
            if not role:
                return jsonify({"code": 403, "message": }), 403

            data = request.get_json(silent=True) or {}
            dataset = data.get(dataset_param, "")

            if dataset:
                allowed = _get_allowed_datasets_for_role(role)
                if dataset not in allowed:
                    logger.warning(
                        "权限拒绝: user_id=%s, role=%s, dataset=%s",
                        user_id, role, dataset,
                    )
                    return jsonify({
                        "code": 403,
                        "message": f"角色 {role!r} 无权访问数据集 {dataset!r}",
                    }), 403

            return fn(*args, **kwargs)
        return wrapper
    return decorator

def require_authenticated(fn: Callable):
    
    @wraps(fn)
    def wrapper(*args, **kwargs):
        user_id = request.headers.get("X-User-ID", "").strip()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401
        return fn(*args, **kwargs)
    return wrapper

def get_current_user_id() -> Optional[str]:
    
    return request.headers.get("X-User-ID", "").strip() or None

def get_current_user_role() -> Optional[str]:
    
    return request.headers.get("X-User-Role", "").strip() or None
