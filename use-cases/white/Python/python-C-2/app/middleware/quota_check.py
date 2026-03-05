

import logging
from functools import wraps
from flask import request, jsonify

logger = logging.getLogger(__name__)

MAX_FILE_SIZE_BYTES = 200 * 1024 * 1024

def check_quota_before_upload(fn):
    @wraps(fn)
    def wrapper(*args, **kwargs):
        user_id = request.headers.get("X-User-ID", "").strip()
        if not user_id:
            return fn(*args, **kwargs)

        content_length = request.content_length
        if content_length is not None and content_length > MAX_FILE_SIZE_BYTES:
            return jsonify({"code": 413, "message": }), 413

        try:
            from app.services.quota_service import QuotaService
            quota_svc = QuotaService()
            usage = quota_svc.get_usage(user_id)
            limit_bytes = quota_svc.get_limit_bytes(user_id)

            if usage["file_count"] >= 1000:
                return jsonify({
                    "code": 429,
                    "message": ,
                    "used": usage["file_count"],
                }), 429

            if content_length is not None:
                if usage["total_bytes"] + content_length > limit_bytes:
                    return jsonify({
                        "code": 429,
                        "message": ,
                        "available_bytes": max(0, limit_bytes - usage["total_bytes"]),
                    }), 429

        except Exception as e:
            logger.error("配额检查异常: user=%s, error=%s", user_id, str(e))

        return fn(*args, **kwargs)
    return wrapper

def attach_quota_headers(response, user_id: str):
    try:
        from app.services.quota_service import QuotaService
        quota_svc = QuotaService()
        usage = quota_svc.get_usage(user_id)
        limit_bytes = quota_svc.get_limit_bytes(user_id)
        response.headers["X-Quota-Used-Bytes"] = str(usage["total_bytes"])
        response.headers["X-Quota-Limit-Bytes"] = str(limit_bytes)
        response.headers["X-Quota-Used-Files"] = str(usage["file_count"])
    except Exception:
        pass
    return response
