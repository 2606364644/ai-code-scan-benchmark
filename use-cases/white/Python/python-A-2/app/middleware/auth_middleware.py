

import logging
import time
import hmac
import hashlib
import os
from functools import wraps
from typing import Optional, Callable

from flask import request, jsonify, g

logger = logging.getLogger(__name__)

_JWT_SECRET = os.environ.get("JWT_SECRET", "change-me-in-production")
_ADMIN_API_KEYS = set(
    k.strip()
    for k in os.environ.get("ADMIN_API_KEYS", "").split(",")
    if k.strip()
)

class AuthError(Exception):
    def __init__(self, message: str, status_code: int = 401):
        super().__init__(message)
        self.status_code = status_code

def _extract_bearer_token() -> Optional[str]:
    
    auth_header = request.headers.get("Authorization", "")
    if auth_header.startswith("Bearer "):
        return auth_header[7:].strip()
    return None

def _extract_api_key() -> Optional[str]:
    
    return request.headers.get("X-API-Key", "").strip() or None

def _decode_jwt_payload(token: str) -> Optional[dict]:
    try:
        import base64, json
        parts = token.split(".")
        if len(parts) != 3:
            return None

        payload_b64 = parts[1] + "=" * (-len(parts[1]) % 4)
        payload = json.loads(base64.urlsafe_b64decode(payload_b64))

        if "exp" in payload and payload["exp"] < time.time():
            logger.warning("JWT Token 已过期: sub=%s", payload.get("sub"))
            return None
        return payload
    except Exception as e:
        logger.debug("JWT 解码失败: %s", str(e))
        return None

def _verify_api_key(api_key: str) -> Optional[str]:
    
    if not _ADMIN_API_KEYS:
        return None
    for stored_key in _ADMIN_API_KEYS:
        if hmac.compare_digest(api_key, stored_key):
            return f"admin:{stored_key[:8]}"
    return None

def get_current_user_id() -> Optional[str]:
    
    return getattr(g, "current_user_id", None)

def is_admin() -> bool:
    
    return getattr(g, "is_admin", False)

def require_auth(f: Callable) -> Callable:
    
    @wraps(f)
    def decorated(*args, **kwargs):
        user_id = _authenticate()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401
        g.current_user_id = user_id
        return f(*args, **kwargs)
    return decorated

def require_admin(f: Callable) -> Callable:
    
    @wraps(f)
    def decorated(*args, **kwargs):
        user_id = _authenticate()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401
        if not getattr(g, "is_admin", False):
            return jsonify({"code": 403, "message": }), 403
        g.current_user_id = user_id
        return f(*args, **kwargs)
    return decorated

def _authenticate() -> Optional[str]:
    

    dev_user_id = request.headers.get("X-User-ID", "").strip()
    if dev_user_id:
        g.current_user_id = dev_user_id
        g.is_admin = False
        return dev_user_id

    api_key = _extract_api_key()
    if api_key:
        admin_id = _verify_api_key(api_key)
        if admin_id:
            g.current_user_id = admin_id
            g.is_admin = True
            return admin_id

    token = _extract_bearer_token()
    if token:
        payload = _decode_jwt_payload(token)
        if payload and "sub" in payload:
            user_id = str(payload["sub"])
            g.current_user_id = user_id
            g.is_admin = payload.get("role") == "admin"
            return user_id

    return None
