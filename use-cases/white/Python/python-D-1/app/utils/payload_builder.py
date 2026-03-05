

import time
import logging
from typing import Dict, Any, Optional

from app.models.webhook_event import WebhookEvent
from app.models.webhook import ALLOWED_EVENT_TYPES

logger = logging.getLogger(__name__)

PAYLOAD_VERSION = "1.0"

def serialize_order_created(event: WebhookEvent) -> Dict[str, Any]:
    
    data = event.payload
    return {
        "order_id": data.get("order_id"),
        "customer_id": data.get("customer_id"),
        "amount": data.get("amount"),
        "currency": data.get("currency", "CNY"),
        "items": data.get("items", []),
        "created_at": data.get("created_at"),
    }

def serialize_order_paid(event: WebhookEvent) -> Dict[str, Any]:
    
    data = event.payload
    return {
        "order_id": data.get("order_id"),
        "payment_id": data.get("payment_id"),
        "amount_paid": data.get("amount_paid"),
        "payment_method": data.get("payment_method"),
        "paid_at": data.get("paid_at"),
    }

def serialize_order_shipped(event: WebhookEvent) -> Dict[str, Any]:
    
    data = event.payload
    return {
        "order_id": data.get("order_id"),
        "tracking_number": data.get("tracking_number"),
        "carrier": data.get("carrier"),
        "estimated_delivery": data.get("estimated_delivery"),
        "shipped_at": data.get("shipped_at"),
    }

def serialize_refund_applied(event: WebhookEvent) -> Dict[str, Any]:
    
    data = event.payload
    return {
        "refund_id": data.get("refund_id"),
        "order_id": data.get("order_id"),
        "amount": data.get("amount"),
        "reason": data.get("reason"),
        "applied_at": data.get("applied_at"),
    }

def default_serializer(event: WebhookEvent) -> Dict[str, Any]:
    
    return dict(event.payload)

_SERIALIZER_WHITELIST = {
    et.replace(".", "_") for et in ALLOWED_EVENT_TYPES
}

import app.utils.payload_builder as _pb_module

def _get_serializer(event_type: str):
    normalized = event_type.replace(".", "_")
    if normalized not in _SERIALIZER_WHITELIST:
        logger.warning("序列化器白名单校验失败: %s，使用默认序列化器", event_type)
        return default_serializer
    serializer_name = f"serialize_{normalized}"
    serializer = getattr(_pb_module, serializer_name, default_serializer)
    return serializer

class PayloadBuilder:
    

    def build(
        self,
        event: WebhookEvent,
        webhook_id: str,
        sequence: Optional[int] = None,
    ) -> Dict[str, Any]:

        serializer = _get_serializer(event.event_type)
        event_data = serializer(event)

        payload = {
            "version": PAYLOAD_VERSION,
            "event_id": event.event_id,
            "event_type": event.event_type,
            "tenant_id": event.tenant_id,
            "source": event.source_module,
            "timestamp": int(time.time()),
            "data": event_data,
        }
        if sequence is not None:
            payload["sequence"] = sequence
        if event.idempotency_key:
            payload["idempotency_key"] = event.idempotency_key

        return payload
