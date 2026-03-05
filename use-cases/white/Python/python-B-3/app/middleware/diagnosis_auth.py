

import logging
import functools
from flask import request, jsonify, g

logger = logging.getLogger(__name__)

_OPERATOR_ROLES: dict = {
    "ops-001": ["ops", "viewer"],
    "ops-002": ["ops"],
    "admin-001": ["ops", "admin", "viewer"],
}

REQUIRED_ROLE_OPS = "ops"
REQUIRED_ROLE_ADMIN = "admin"

def _resolve_operator_roles(operator_id: str) -> list:
    
    return _OPERATOR_ROLES.get(operator_id, [])

def require_ops_role(f):
    @functools.wraps(f)
    def decorated(*args, **kwargs):
        operator_id = request.headers.get("X-Operator-ID", "").strip()
        if not operator_id:
            return jsonify({"code": 401, "message": }), 401

        roles = _resolve_operator_roles(operator_id)
        if REQUIRED_ROLE_OPS not in roles:
            logger.warning(
                "权限拒绝: operator_id=%s 尝试访问 %s，缺少 ops 角色",
                operator_id,
                request.path,
            )
            return jsonify({"code": 403, "message": }), 403

        g.operator_id = operator_id
        g.operator_roles = roles
        return f(*args, **kwargs)
    return decorated

def require_admin_role(f):
    
    @functools.wraps(f)
    def decorated(*args, **kwargs):
        operator_id = request.headers.get("X-Operator-ID", "").strip()
        if not operator_id:
            return jsonify({"code": 401, "message": }), 401

        roles = _resolve_operator_roles(operator_id)
        if REQUIRED_ROLE_ADMIN not in roles:
            logger.warning(
                "管理员权限拒绝: operator_id=%s, path=%s",
                operator_id,
                request.path,
            )
            return jsonify({"code": 403, "message": }), 403

        g.operator_id = operator_id
        g.operator_roles = roles
        return f(*args, **kwargs)
    return decorated

def get_current_operator_id() -> str:
    
    return getattr(g, "operator_id", "")

def register_auth_middleware(app) -> None:
    
    @app.before_request
    def check_diagnosis_routes():
        if not request.path.startswith("/api/internal/"):
            return None
        operator_id = request.headers.get("X-Operator-ID", "").strip()
        if not operator_id:
            return jsonify({"code": 401, "message": }), 401
        return None
