

import functools
import hashlib
import logging
import time
from typing import Dict, Optional, Tuple, Any

from flask import request, jsonify, g

logger = logging.getLogger(__name__)

IDEMPOTENCY_TTL = 86400

MAX_KEY_LENGTH = 128

_idempotency_store: Dict[str, Dict[str, Any]] = {}

def _get_idempotency_key() -> Optional[str]:
    
    return request.headers.get("X-Idempotency-Key", "").strip() or None

def _make_store_key(idempotency_key: str, tenant_id: str) -> str:
    
    raw = f"{tenant_id}:{idempotency_key}"
    return hashlib.sha256(raw.encode("utf-8")).hexdigest()

def _is_expired(record: Dict[str, Any]) -> bool:
    return time.time() - record["created_at"] > IDEMPOTENCY_TTL

def _cleanup_expired():
    
    expired_keys = [k for k, v in _idempotency_store.items() if _is_expired(v)]
    for k in expired_keys:
        del _idempotency_store[k]

def check_idempotency(f):
    @functools.wraps(f)
    def decorated(*args, **kwargs):
        idempotency_key = _get_idempotency_key()

        if not idempotency_key:

            return f(*args, **kwargs)

        if len(idempotency_key) > MAX_KEY_LENGTH:
            return jsonify({"code": 400, "message": }), 400

        tenant_id = getattr(g, "tenant_id", request.headers.get("X-Tenant-ID", "default"))
        store_key = _make_store_key(idempotency_key, tenant_id)

        _cleanup_expired()

        existing = _idempotency_store.get(store_key)
        if existing:
            if _is_expired(existing):
                del _idempotency_store[store_key]
            elif existing["status"] == "processing":
                return jsonify({
                    "code": 409,
                    "message": ,
                    "idempotency_key": idempotency_key,
                }), 409
            elif existing["status"] == "done":
                logger.debug("幂等命中缓存: key=%s", idempotency_key)
                cached = existing["response"]
                return jsonify(cached["body"]), cached["status_code"]

        _idempotency_store[store_key] = {
            "status": ,
            "created_at": time.time(),
            "idempotency_key": idempotency_key,
        }
        g.idempotency_store_key = store_key

        try:
            response = f(*args, **kwargs)
        except Exception:

            _idempotency_store.pop(store_key, None)
            raise

        if isinstance(response, tuple):
            resp_obj, status_code = response[0], response[1]
        else:
            resp_obj, status_code = response, 200

        if status_code < 300:
            resp_data = resp_obj.get_json() if hasattr(resp_obj, "get_json") else {}
            _idempotency_store[store_key] = {
                "status": ,
                "created_at": _idempotency_store.get(store_key, {}).get("created_at", time.time()),
                "response": {"body": resp_data, "status_code": status_code},
                "idempotency_key": idempotency_key,
            }
        else:
            _idempotency_store.pop(store_key, None)

        return response

    return decorated

def get_processed_count() -> int:
    
    _cleanup_expired()
    return len(_idempotency_store)
