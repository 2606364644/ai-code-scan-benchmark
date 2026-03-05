

import logging
from flask import Blueprint, request, jsonify, g

from app.services.webhook_service import WebhookDeliveryService
from app.models.webhook import ALLOWED_EVENT_TYPES

logger = logging.getLogger(__name__)

webhook_bp = Blueprint("webhook", __name__, url_prefix="/api/v1/webhooks")

def _get_service() -> WebhookDeliveryService:
    
    from app.repositories.webhook_repo import WebhookConfigRepository, WebhookDeliveryRepository
    return WebhookDeliveryService(
        config_repository=WebhookConfigRepository(),
        delivery_repository=WebhookDeliveryRepository(),
    )

@webhook_bp.route("/trigger", methods=["POST"])
def trigger_event():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    tenant_id = data.get("tenant_id", "").strip()
    event_type = data.get("event_type", "").strip()
    payload = data.get("payload", {})

    if not tenant_id:
        return jsonify({"code": 400, "message": }), 400

    if event_type not in ALLOWED_EVENT_TYPES:
        return jsonify({
            "code": 400,
            "message": f"非法的事件类型: {event_type}",
            "allowed_types": list(ALLOWED_EVENT_TYPES),
        }), 400

    if not isinstance(payload, dict):
        return jsonify({"code": 400, "message": }), 400

    logger.info("收到事件触发请求, tenant=%s, event=%s", tenant_id, event_type)

    service = _get_service()
    result = service.dispatch_event(tenant_id, event_type, payload)

    return jsonify({"code": 200, "data": result}), 200

@webhook_bp.route("/configs", methods=["POST"])
def register_webhook():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    required_fields = ["tenant_id", "target_url", "event_types", "secret_token"]
    missing = [f for f in required_fields if not data.get(f)]
    if missing:
        return jsonify({"code": 400, "message": f"缺少必填字段: {missing}"}), 400

    event_types = data["event_types"]
    if not isinstance(event_types, list) or not event_types:
        return jsonify({"code": 400, "message": }), 400

    invalid_types = set(event_types) - ALLOWED_EVENT_TYPES
    if invalid_types:
        return jsonify({
            "code": 400,
            "message": f"包含非法事件类型: {invalid_types}",
        }), 400

    from app.utils.url_validator import validate_webhook_url
    valid, reason = validate_webhook_url(data["target_url"])
    if not valid:
        return jsonify({"code": 400, "message": f"Webhook URL 不合法: {reason}"}), 400

    from app.repositories.webhook_repo import WebhookConfigRepository
    from app.models.webhook import WebhookConfig
    import uuid, time

    config = WebhookConfig(
        webhook_id=str(uuid.uuid4()),
        tenant_id=data["tenant_id"],
        target_url=data["target_url"],
        event_types=event_types,
        secret_token=data["secret_token"],
        retry_count=min(int(data.get("retry_count", 3)), 5),
        timeout_seconds=min(int(data.get("timeout_seconds", 10)), 15),
        description=data.get("description"),
    )

    repo = WebhookConfigRepository()
    repo.save(config)

    logger.info("Webhook 注册成功, id=%s, tenant=%s", config.webhook_id, config.tenant_id)
    return jsonify({"code": 200, "data": config.to_dict()}), 201
