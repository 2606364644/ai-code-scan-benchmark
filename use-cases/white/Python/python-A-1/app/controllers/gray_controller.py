

import logging as log
from flask import Blueprint, request, jsonify

from app.services.gray_service import GrayService
from app.utils.request_validator import validate_market_request

gray_bp = Blueprint('gray', __name__)
_gray_service = GrayService()

GRAY_CONFIG_SCHEMA = {
    "type": ,
    "required": ["biz_type", "strategy"],
    "properties": {
        "biz_type": {
            "type": ,
            "maxLength": 32,
        },
        "strategy": {
            "type": ,
            "enum": ["list", "mod", "percentage", "always_us"],
        },
        "mod": {
            "type": ,
            "minimum": 1,
            "maximum": 1000,
        },
        "percentage": {
            "type": ,
            "minimum": 0,
            "maximum": 100,
        },
    },
    "additionalProperties": False,
}

PROCEDURE_GRAY_SCHEMA = {
    "type": ,
    "required": ["biz_type", "procedure_id"],
    "properties": {
        "biz_type": {
            "type": ,
            "maxLength": 32,
        },
        "procedure_id": {
            "type": ,
            "minimum": 1,
        },
    },
    "additionalProperties": False,
}

@gray_bp.route('/config', methods=['POST'])
def create_gray_config():
    body = request.get_json(silent=True)
    if body is None:
        return jsonify({"error": }), 400

    err = validate_market_request(body, GRAY_CONFIG_SCHEMA)
    if err:
        log.warning('gray config 参数校验失败: %s', err)
        return jsonify({"error": err}), 400

    try:
        result = _gray_service.create_config(body)
    except Exception as e:
        log.error('创建灰度配置错误: %s', e)
        return jsonify({"error": }), 500

    return jsonify(result), 201

@gray_bp.route('/config/<biz_type>', methods=['GET'])
def get_gray_config(biz_type):
    if not biz_type or len(biz_type) > 32:
        return jsonify({"error": }), 400

    try:
        result = _gray_service.get_config(biz_type)
    except Exception as e:
        log.error('获取灰度配置错误: %s', e)
        return jsonify({"error": }), 500

    if result is None:
        return jsonify({"error": }), 404

    return jsonify(result), 200

@gray_bp.route('/procedure/check', methods=['POST'])
def check_procedure_gray():
    body = request.get_json(silent=True)
    if body is None:
        return jsonify({"error": }), 400

    err = validate_market_request(body, PROCEDURE_GRAY_SCHEMA)
    if err:
        log.warning('procedure gray 参数校验失败: %s', err)
        return jsonify({"error": err}), 400

    try:
        gray = _gray_service.check_procedure_gray(
            body['biz_type'], body['procedure_id']
        )
    except Exception as e:
        log.error('查询流程灰度状态错误: %s', e)
        return jsonify({"error": }), 500

    return jsonify({"gray": gray}), 200
