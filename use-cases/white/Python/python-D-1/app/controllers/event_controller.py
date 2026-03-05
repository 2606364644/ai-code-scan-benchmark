

import asyncio
import logging

from flask import Blueprint, request, jsonify, g

from app.models.webhook_event import WebhookEvent
from app.models.webhook import ALLOWED_EVENT_TYPES
from app.services.event_dispatcher import EventDispatcher
from app.middleware.event_auth import require_service_auth, require_tenant_header
from app.middleware.idempotency import check_idempotency

logger = logging.getLogger(__name__)

event_bp = Blueprint("event", __name__, url_prefix="/api/v1/events")

def _run_async(coro):
    
    try:
        loop = asyncio.get_event_loop()
        if loop.is_closed():
            loop = asyncio.new_event_loop()
            asyncio.set_event_loop(loop)
    except RuntimeError:
        loop = asyncio.new_event_loop()
        asyncio.set_event_loop(loop)
    return loop.run_until_complete(coro)

@event_bp.route("/trigger", methods=["POST"])
@require_service_auth
@require_tenant_header
@check_idempotency
def trigger_event():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    event_type = data.get("event_type", "").strip()
    payload = data.get("payload", {})
    idempotency_key = data.get("idempotency_key") or request.headers.get("X-Idempotency-Key")

    if event_type not in ALLOWED_EVENT_TYPES:
        return jsonify({
            "code": 400,
            "message": f"非法的事件类型: {event_type}",
            "allowed": sorted(ALLOWED_EVENT_TYPES),
        }), 400

    if not isinstance(payload, dict):
        return jsonify({"code": 400, "message": }), 400

    tenant_id = g.tenant_id
    source_service = getattr(g, "source_service", "unknown")

    try:

        event = WebhookEvent.create(
            event_type=event_type,
            tenant_id=tenant_id,
            source_module=source_service,
            payload=payload,
            idempotency_key=idempotency_key,
        )
    except ValueError as exc:
        return jsonify({"code": 400, "message": str(exc)}), 400

    logger.info(
        "收到事件触发请求: event_id=%s, type=%s, tenant=%s, source=%s",
        event.event_id, event_type, tenant_id, source_service,
    )

    dispatcher = EventDispatcher()
    result = _run_async(dispatcher.dispatch(event))

    return jsonify({"code": 200, "data": result}), 200

@event_bp.route("/types", methods=["GET"])
def list_event_types():
    
    return jsonify({
        "code": 200,
        "data": {"event_types": sorted(ALLOWED_EVENT_TYPES)},
    }), 200

@event_bp.route("/status/<event_id>", methods=["GET"])
@require_service_auth
@require_tenant_header
def get_event_status(event_id: str):
    if not event_id or len(event_id) > 64:
        return jsonify({"code": 400, "message": }), 400

    from app.repositories.delivery_repo import DeliveryLogRepository
    repo = DeliveryLogRepository()
    logs = repo.find_by_event_id(event_id)

    if not logs:
        return jsonify({"code": 404, "message": }), 404

    summary = {
        "event_id": event_id,
        "total": len(logs),
        "success": sum(1 for l in logs if l.is_success()),
        "failed": sum(1 for l in logs if not l.is_success()),
        "records": [l.to_dict() for l in logs],
    }
    return jsonify({"code": 200, "data": summary}), 200
