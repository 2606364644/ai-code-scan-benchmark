

import functools
import hashlib
import logging
import os
import time
from typing import Optional

from flask import request, jsonify, g

logger = logging.getLogger(__name__)

_SERVICE_TOKEN_HASH = os.environ.get(
    "INTERNAL_SERVICE_TOKEN_HASH",
    hashlib.sha256(b"dev-only-insecure-token").hexdigest(),
)

AUTH_HEADER = "X-Internal-Service-Token"

TRUSTED_SOURCES = {
    "order-service",
    "payment-service",
    "logistics-service",
    "refund-service",
}

def _verify_service_token(token: str) -> bool:
    if not token:
        return False
    token_hash = hashlib.sha256(token.encode("utf-8")).hexdigest()
    return token_hash == _SERVICE_TOKEN_HASH

def _extract_source(request_headers: dict) -> Optional[str]:
    
    return request_headers.get("X-Source-Service")

def require_service_auth(f):
    @functools.wraps(f)
    def decorated(*args, **kwargs):
        token = request.headers.get(AUTH_HEADER, "")
        if not _verify_service_token(token):
            logger.warning(
                "内部服务认证失败, path=%s, ip=%s",
                request.path,
                request.remote_addr,
            )
            return jsonify({"code": 401, "message": }), 401

        source = _extract_source(request.headers)
        if source and source not in TRUSTED_SOURCES:
            logger.warning("未知来源服务: %s", source)
            return jsonify({"code": 403, "message": f"未知来源服务: {source}"}), 403

        g.source_service = source or "unknown"
        g.auth_time = time.time()
        return f(*args, **kwargs)

    return decorated

def require_tenant_header(f):
    @functools.wraps(f)
    def decorated(*args, **kwargs):
        tenant_id = request.headers.get("X-Tenant-ID", "").strip()
        if not tenant_id:
            return jsonify({"code": 400, "message": }), 400
        if len(tenant_id) > 64:
            return jsonify({"code": 400, "message": }), 400
        g.tenant_id = tenant_id
        return f(*args, **kwargs)

    return decorated

def rate_limit_by_tenant(max_per_minute: int = 100):
    _counters: dict = {}

    def decorator(f):
        @functools.wraps(f)
        def decorated(*args, **kwargs):
            tenant_id = getattr(g, "tenant_id", request.headers.get("X-Tenant-ID", ""))
            now = int(time.time() // 60)
            key = f"{tenant_id}:{now}"
            count = _counters.get(key, 0) + 1
            _counters[key] = count

            expired = [k for k in list(_counters.keys()) if not k.endswith(str(now)) and not k.endswith(str(now - 1))]
            for k in expired:
                _counters.pop(k, None)

            if count > max_per_minute:
                logger.warning("租户限流触发: tenant=%s", tenant_id)
                return jsonify({"code": 429, "message": }), 429

            return f(*args, **kwargs)
        return decorated
    return decorator
