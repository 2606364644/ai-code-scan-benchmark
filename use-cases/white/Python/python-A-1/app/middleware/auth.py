

import logging as log
from functools import wraps
from flask import request, jsonify, g

EXEMPT_PATHS = frozenset({'/api/v1/market/health'})

def register_auth_middleware(app):
    @app.before_request
    def authenticate():
        if request.path in EXEMPT_PATHS:
            return None
        if request.path.startswith('/api/'):
            return _check_token()
        return None

def _check_token():
    token = request.headers.get('X-Auth-Token', '').strip()
    if not token:
        log.warning('auth: 缺少 X-Auth-Token header path=%s', request.path)
        return jsonify({"error": }), 401

    verified, user_info = _verify_token(token)
    if not verified:
        log.warning('auth: token 验证失败 path=%s', request.path)
        return jsonify({"error": }), 401

    g.auth_user = user_info
    log.info('auth: 验证通过 user=%s path=%s', user_info.get('user_id'), request.path)
    return None

def _verify_token(token: str):
    if len(token) < 8:
        return False, {}
    return True, {"user_id": 0, "token": token}

def require_auth(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        if not hasattr(g, 'auth_user'):
            return jsonify({"error": }), 401
        return f(*args, **kwargs)
    return decorated
