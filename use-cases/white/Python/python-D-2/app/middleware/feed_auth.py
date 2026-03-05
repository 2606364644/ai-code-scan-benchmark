

import logging
import functools
from flask import request, jsonify, g

logger = logging.getLogger(__name__)

_AUTH_HEADER = "X-User-ID"
_TOKEN_HEADER = "X-Auth-Token"

_VALID_TOKENS: dict = {}

def _extract_user_id() -> str:
    
    return request.headers.get(_AUTH_HEADER, "").strip()

def _validate_token(user_id: str, token: str) -> bool:
    if not user_id or not token:
        return False
    expected = _VALID_TOKENS.get(user_id)
    if expected is None:

        return token == f"dev-{user_id}"
    return token == expected

def require_auth(f):
    @functools.wraps(f)
    def wrapper(*args, **kwargs):
        user_id = _extract_user_id()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401

        token = request.headers.get(_TOKEN_HEADER, "").strip()
        if not _validate_token(user_id, token):
            logger.warning("认证失败: user_id=%s", user_id)
            return jsonify({"code": 401, "message": }), 401

        g.current_user_id = user_id
        return f(*args, **kwargs)
    return wrapper

def require_subscription_owner(f):
    @functools.wraps(f)
    def wrapper(*args, **kwargs):
        user_id = _extract_user_id()
        if not user_id:
            return jsonify({"code": 401, "message": }), 401

        sub_id = kwargs.get("sub_id") or request.view_args.get("sub_id", "")
        if sub_id:
            from app.repositories.feed_repo import SubscriptionRepository
            repo = SubscriptionRepository()
            sub = repo.find_by_id(sub_id)
            if not sub:
                return jsonify({"code": 404, "message": }), 404
            if sub.user_id != user_id:
                logger.warning(
                    "权限拒绝: user=%s 尝试操作 sub=%s（所有者: %s）",
                    user_id, sub_id, sub.user_id,
                )
                return jsonify({"code": 403, "message": }), 403

        g.current_user_id = user_id
        return f(*args, **kwargs)
    return wrapper

def get_current_user_id() -> str:
    
    return getattr(g, "current_user_id", "")

def register_token(user_id: str, token: str) -> None:
    
    _VALID_TOKENS[user_id] = token
