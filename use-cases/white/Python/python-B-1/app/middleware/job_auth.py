

import logging
from functools import wraps
from flask import request, jsonify, g

logger = logging.getLogger(__name__)

def _get_current_user_id() -> str:
    
    return request.headers.get("X-User-ID", "").strip()

def _get_current_user_role() -> str:
    
    return request.headers.get("X-User-Role", "user").strip().lower()

def require_auth(f):
    
    @wraps(f)
    def decorated(*args, **kwargs):
        user_id = _get_current_user_id()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401
        g.current_user_id = user_id
        g.current_user_role = _get_current_user_role()
        return f(*args, **kwargs)
    return decorated

def require_admin_role(f):
    
    @wraps(f)
    def decorated(*args, **kwargs):
        user_id = _get_current_user_id()
        role = _get_current_user_role()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401
        if role != "admin":
            logger.warning("权限不足: user_id=%s, role=%s", user_id, role)
            return jsonify({"code": 403, "message": }), 403
        g.current_user_id = user_id
        g.current_user_role = role
        return f(*args, **kwargs)
    return decorated

def require_task_owner(task_repository):
    def decorator(f):
        @wraps(f)
        def decorated(*args, **kwargs):
            user_id = _get_current_user_id()
            role = _get_current_user_role()

            if not user_id:
                return jsonify({"code": 401, "message": }), 401

            task_id = kwargs.get("task_id") or (args[0] if args else None)
            if not task_id:
                return jsonify({"code": 400, "message": }), 400

            task = task_repository.find_by_id(task_id)
            if task is None:
                return jsonify({"code": 404, "message": }), 404

            if role != "admin" and task.user_id != user_id:
                logger.warning(
                    "任务访问被拒绝: user_id=%s 尝试访问 task_id=%s (owner=%s)",
                    user_id, task_id, task.user_id,
                )
                return jsonify({"code": 403, "message": }), 403

            g.current_user_id = user_id
            g.current_user_role = role
            g.task = task
            return f(*args, **kwargs)
        return decorated
    return decorator
