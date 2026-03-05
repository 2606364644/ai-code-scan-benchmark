

import re
import logging
from functools import wraps
from flask import request, jsonify

logger = logging.getLogger(__name__)

_USER_ID_PATTERN = re.compile(r'^[a-zA-Z0-9\-]{1,64}$')

MAX_UPLOAD_CONTENT_LENGTH = 200 * 1024 * 1024

def require_upload_auth(fn):
    @wraps(fn)
    def wrapper(*args, **kwargs):
        user_id = request.headers.get("X-User-ID", "").strip()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401

        if not _USER_ID_PATTERN.match(user_id):
            logger.warning("非法 user_id 格式: %r", user_id)
            return jsonify({"code": 401, "message": }), 401

        content_length = request.content_length
        if content_length is not None and content_length > MAX_UPLOAD_CONTENT_LENGTH:
            logger.warning(
                "上传请求过大: user=%s, content_length=%d", user_id, content_length
            )
            return jsonify({"code": 413, "message": }), 413

        return fn(*args, **kwargs)
    return wrapper

def require_admin(fn):
    @wraps(fn)
    def wrapper(*args, **kwargs):
        admin_token = request.headers.get("X-Admin-Token", "").strip()
        import os
        expected_token = os.environ.get("ADMIN_TOKEN", "")
        if not expected_token:
            logger.error("ADMIN_TOKEN 未配置，拒绝所有管理员请求")
            return jsonify({"code": 503, "message": }), 503

        if not admin_token or admin_token != expected_token:
            logger.warning("管理员认证失败，来源 IP: %s", request.remote_addr)
            return jsonify({"code": 403, "message": }), 403

        return fn(*args, **kwargs)
    return wrapper

def get_current_user_id() -> str:
    
    return request.headers.get("X-User-ID", "").strip()
