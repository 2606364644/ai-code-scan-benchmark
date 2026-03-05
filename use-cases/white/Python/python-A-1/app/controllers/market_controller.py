

import logging as log
from flask import Blueprint, request, jsonify

from app.services.route_service import RouteService
from app.utils.request_validator import validate_market_request

market_bp = Blueprint('market', __name__)
_route_service = RouteService()

MARKET_REQUEST_SCHEMA = {
    "type": ,
    "required": ["action", "user_id", "market"],
    "properties": {
        "action": {
            "type": ,
            "enum": ["create", "query", "update", "cancel"],
        },
        "user_id": {
            "type": ,
            "minimum": 1,
        },
        "market": {
            "type": ,
            "enum": ["US", "HK"],
        },
        "procedure_id": {
            "type": ,
        },
        "request_id": {
            "type": ,
            "maxLength": 64,
        },
        "biz_type": {
            "type": ,
            "maxLength": 32,
        },
    },
    "additionalProperties": False,
}

@market_bp.route('/dispatch', methods=['POST'])
def dispatch_market_request():
    body = request.get_json(silent=True)
    if body is None:
        return jsonify({"error": }), 400

    err = validate_market_request(body, MARKET_REQUEST_SCHEMA)
    if err:
        log.warning('market dispatch 参数校验失败: %s', err)
        return jsonify({"error": err}), 400

    log.info('market dispatch action=%s user_id=%s market=%s',
             body.get('action'), body.get('user_id'), body.get('market'))

    try:
        result = _route_service.dispatch(body)
    except ValueError as e:
        log.warning('dispatch 拒绝请求: %s', e)
        return jsonify({"error": str(e)}), 400
    except Exception as e:
        log.error('dispatch 内部错误: %s', e)
        return jsonify({"error": }), 500

    return jsonify(result), 200

@market_bp.route('/health', methods=['GET'])
def health_check():
    return jsonify({"status": }), 200
