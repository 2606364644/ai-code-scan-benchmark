

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

WEBHOOK_STATUS_ACTIVE = "active"
WEBHOOK_STATUS_DISABLED = "disabled"

EVENT_TYPE_ORDER_CREATED = "order.created"
EVENT_TYPE_ORDER_PAID = "order.paid"
EVENT_TYPE_ORDER_SHIPPED = "order.shipped"
EVENT_TYPE_REFUND_APPLIED = "refund.applied"

ALLOWED_EVENT_TYPES = {
    EVENT_TYPE_ORDER_CREATED,
    EVENT_TYPE_ORDER_PAID,
    EVENT_TYPE_ORDER_SHIPPED,
    EVENT_TYPE_REFUND_APPLIED,
}

@dataclass
class WebhookConfig:
    
    webhook_id: str
    tenant_id: str
    target_url: str
    event_types: List[str]
    secret_token: str
    status: str = WEBHOOK_STATUS_ACTIVE
    retry_count: int = 3
    timeout_seconds: int = 10
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)
    description: Optional[str] = None
    headers: Dict[str, str] = field(default_factory=dict)
    metadata: Dict[str, Any] = field(default_factory=dict)

    def is_active(self) -> bool:
        return self.status == WEBHOOK_STATUS_ACTIVE

    def to_dict(self) -> dict:
        return {
            "webhook_id": self.webhook_id,
            "tenant_id": self.tenant_id,
            "target_url": self.target_url,
            "event_types": self.event_types,
            "status": self.status,
            "retry_count": self.retry_count,
            "timeout_seconds": self.timeout_seconds,
            "created_at": self.created_at,
            "description": self.description,
        }

@dataclass
class WebhookDeliveryRecord:
    
    record_id: str
    webhook_id: str
    event_type: str
    payload: Dict[str, Any]
    response_status: Optional[int] = None
    response_body: Optional[str] = None
    attempt_count: int = 0
    success: bool = False
    delivered_at: Optional[float] = None
    error_message: Optional[str] = None

    def mark_success(self, status_code: int, body: str):
        self.response_status = status_code
        self.response_body = body
        self.success = True
        self.delivered_at = time.time()

    def mark_failure(self, error: str, status_code: Optional[int] = None):
        self.error_message = error
        self.response_status = status_code
        self.attempt_count += 1
