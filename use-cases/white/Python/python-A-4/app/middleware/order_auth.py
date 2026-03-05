

import logging
from functools import wraps
from typing import Optional, Set

from flask import request, jsonify, g

logger = logging.getLogger(__name__)

_RECONCILE_ALLOWED_ROLES: Set[str] = {"admin", "finance", "reconcile_operator"}

_STATS_ALLOWED_ROLES: Set[str] = {"admin", "finance", "analyst", "reconcile_operator"}

def _extract_user_context() -> Optional[dict]:
    user_id = request.headers.get("X-User-ID", "").strip()
    operator_id = request.headers.get("X-Operator-ID", "").strip()
    role = request.headers.get("X-Role", "").strip()

    if not user_id:
        return None

    return {
        "user_id": user_id,
        "operator_id": operator_id or user_id,
        "role": role,
    }

def require_auth(f):
    
    @wraps(f)
    def decorated(*args, **kwargs):
        ctx = _extract_user_context()
        if ctx is None:
            return jsonify({"code": 401, "message": }), 401
        g.user_ctx = ctx
        return f(*args, **kwargs)
    return decorated

def require_reconcile_role(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        ctx = _extract_user_context()
        if ctx is None:
            return jsonify({"code": 401, "message": }), 401

        role = ctx.get("role", "")
        if role not in _RECONCILE_ALLOWED_ROLES:
            logger.warning(
                "无对账权限: user=%s, role=%r", ctx.get("user_id"), role
            )
            return jsonify({
                "code": 403,
                "message": ,
                "required_roles": sorted(_RECONCILE_ALLOWED_ROLES),
            }), 403

        g.user_ctx = ctx
        return f(*args, **kwargs)
    return decorated

def require_stats_role(f):
    
    @wraps(f)
    def decorated(*args, **kwargs):
        ctx = _extract_user_context()
        if ctx is None:
            return jsonify({"code": 401, "message": }), 401

        role = ctx.get("role", "")
        if role not in _STATS_ALLOWED_ROLES:
            logger.warning(
                "无统计权限: user=%s, role=%r", ctx.get("user_id"), role
            )
            return jsonify({
                "code": 403,
                "message": ,
                "required_roles": sorted(_STATS_ALLOWED_ROLES),
            }), 403

        g.user_ctx = ctx
        return f(*args, **kwargs)
    return decorated
