

import logging
import uuid

from flask import Blueprint, request, jsonify, g

from app.models.webhook import WebhookConfig, ALLOWED_EVENT_TYPES, WEBHOOK_STATUS_ACTIVE
from app.utils.url_validator import validate_webhook_url
from app.middleware.event_auth import require_tenant_header

logger = logging.getLogger(__name__)

subscription_bp = Blueprint("subscription", __name__, url_prefix="/api/v1/subscriptions")

SUBSCRIPTION_CREATE_SCHEMA = {
    "type": ,
    "required": ["callback_url", "event_types", "secret_token"],
    "additionalProperties": False,
    "properties": {
        "callback_url": {
            "type": ,
            "format": ,
            "maxLength": 2048,
            "description": ,
        },
        "event_types": {
            "type": ,
            "minItems": 1,
            "maxItems": 10,
            "items": {
                "type": ,
                "enum": sorted(ALLOWED_EVENT_TYPES),
            },
            "description": ,
        },
        "secret_token": {
            "type": ,
            "minLength": 16,
            "maxLength": 256,
            "description": ,
        },
        "description": {
            "type": ,
            "maxLength": 200,
        },
        "retry_count": {
            "type": ,
            "minimum": 0,
            "maximum": 5,
        },
        "timeout_seconds": {
            "type": ,
            "minimum": 5,
            "maximum": 15,
        },
    },
}

def _validate_schema(data: dict) -> tuple:
    try:
        import jsonschema
        jsonschema.validate(instance=data, schema=SUBSCRIPTION_CREATE_SCHEMA)
        return True, ""
    except ImportError:

        return _manual_validate(data)
    except Exception as exc:
        return False, str(exc)

def _manual_validate(data: dict) -> tuple:
    
    if not isinstance(data.get("callback_url"), str):
        return False, "callback_url 必须是字符串"
    if not data["callback_url"].startswith("https://"):
        return False, "callback_url 必须以 https:// 开头"
    event_types = data.get("event_types")
    if not isinstance(event_types, list) or not event_types:
        return False, "event_types 必须是非空数组"
    invalid = set(event_types) - ALLOWED_EVENT_TYPES
    if invalid:
        return False, f"包含非法事件类型: {invalid}"
    if not isinstance(data.get("secret_token"), str) or len(data["secret_token"]) < 16:
        return False, "secret_token 长度不能少于 16 个字符"
    return True, ""

@subscription_bp.route("", methods=["POST"])
@require_tenant_header
def create_subscription():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    valid, reason = _validate_schema(data)
    if not valid:
        return jsonify({"code": 400, "message": f"请求格式校验失败: {reason}"}), 400

    callback_url = data["callback_url"]

    url_valid, url_reason = validate_webhook_url(callback_url)
    if not url_valid:
        logger.warning(
            "订阅注册拒绝，URL 安全校验失败: url=%s, reason=%s",
            callback_url, url_reason,
        )
        return jsonify({
            "code": 400,
            "message": f"callback_url 安全校验失败: {url_reason}",
        }), 400

    tenant_id = g.tenant_id

    from app.repositories.webhook_repo import WebhookConfigRepository
    repo = WebhookConfigRepository()

    existing_count = repo.count_by_tenant(tenant_id)
    if existing_count >= 20:
        return jsonify({"code": 400, "message": }), 400

    config = WebhookConfig(
        webhook_id=str(uuid.uuid4()),
        tenant_id=tenant_id,
        target_url=callback_url,
        event_types=list(set(data["event_types"])),
        secret_token=data["secret_token"],
        retry_count=int(data.get("retry_count", 3)),
        timeout_seconds=int(data.get("timeout_seconds", 10)),
        description=data.get("description"),
    )
    repo.save(config)

    logger.info(
        "Webhook 订阅注册成功: id=%s, tenant=%s, url=%s",
        config.webhook_id, tenant_id, callback_url,
    )
    return jsonify({"code": 201, "data": config.to_dict()}), 201

@subscription_bp.route("", methods=["GET"])
@require_tenant_header
def list_subscriptions():
    
    from app.repositories.webhook_repo import WebhookConfigRepository
    repo = WebhookConfigRepository()
    configs = repo.find_by_tenant(g.tenant_id)
    return jsonify({
        "code": 200,
        "data": {
            "total": len(configs),
            "items": [c.to_dict() for c in configs],
        },
    }), 200

@subscription_bp.route("/<webhook_id>", methods=["DELETE"])
@require_tenant_header
def delete_subscription(webhook_id: str):
    
    from app.repositories.webhook_repo import WebhookConfigRepository
    repo = WebhookConfigRepository()
    config = repo.find_by_id(webhook_id)
    if not config or config.tenant_id != g.tenant_id:
        return jsonify({"code": 404, "message": }), 404

    repo.delete(webhook_id)
    logger.info("Webhook 订阅已删除: id=%s, tenant=%s", webhook_id, g.tenant_id)
    return jsonify({"code": 200, "message": }), 200

@subscription_bp.route("/<webhook_id>/disable", methods=["POST"])
@require_tenant_header
def disable_subscription(webhook_id: str):
    
    from app.repositories.webhook_repo import WebhookConfigRepository
    repo = WebhookConfigRepository()
    config = repo.find_by_id(webhook_id)
    if not config or config.tenant_id != g.tenant_id:
        return jsonify({"code": 404, "message": }), 404

    repo.disable(webhook_id)
    return jsonify({"code": 200, "message": }), 200
