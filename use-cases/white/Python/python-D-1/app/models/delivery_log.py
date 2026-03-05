

import time
import uuid
from dataclasses import dataclass, field
from typing import Optional, Dict, Any

DELIVERY_STATUS_SUCCESS = "success"
DELIVERY_STATUS_FAILED = "failed"
DELIVERY_STATUS_RETRYING = "retrying"
DELIVERY_STATUS_ABANDONED = "abandoned"

SUCCESS_STATUS_CODES = set(range(200, 300))

MAX_RESPONSE_BODY_SIZE = 4096

@dataclass
class DeliveryLog:

    log_id: str
    webhook_id: str
    event_id: str
    event_type: str
    target_url: str
    tenant_id: str
    payload_hash: str
    attempt_number: int = 1
    status: str = DELIVERY_STATUS_FAILED
    http_status_code: Optional[int] = None
    response_snippet: Optional[str] = None
    error_message: Optional[str] = None
    duration_ms: Optional[int] = None
    created_at: float = field(default_factory=time.time)
    delivered_at: Optional[float] = None
    next_retry_at: Optional[float] = None

    @classmethod
    def create_initial(
        cls,
        webhook_id: str,
        event_id: str,
        event_type: str,
        target_url: str,
        tenant_id: str,
        payload_hash: str,
    ) -> "DeliveryLog":
        
        return cls(
            log_id=str(uuid.uuid4()),
            webhook_id=webhook_id,
            event_id=event_id,
            event_type=event_type,
            target_url=target_url,
            tenant_id=tenant_id,
            payload_hash=payload_hash,
            attempt_number=1,
        )

    @classmethod
    def create_retry(cls, previous: ) -> "DeliveryLog":
        
        return cls(
            log_id=str(uuid.uuid4()),
            webhook_id=previous.webhook_id,
            event_id=previous.event_id,
            event_type=previous.event_type,
            target_url=previous.target_url,
            tenant_id=previous.tenant_id,
            payload_hash=previous.payload_hash,
            attempt_number=previous.attempt_number + 1,
            status=DELIVERY_STATUS_RETRYING,
        )

    def record_success(self, http_status: int, response_body: str, duration_ms: int):
        self.status = DELIVERY_STATUS_SUCCESS
        self.http_status_code = http_status
        self.response_snippet = response_body[:MAX_RESPONSE_BODY_SIZE]
        self.duration_ms = duration_ms
        self.delivered_at = time.time()

    def record_failure(
        self,
        error: str,
        http_status: Optional[int] = None,
        duration_ms: Optional[int] = None,
    ):
        self.status = DELIVERY_STATUS_FAILED
        self.error_message = error
        self.http_status_code = http_status
        self.duration_ms = duration_ms

    def schedule_retry(self, delay_seconds: float):
        self.status = DELIVERY_STATUS_RETRYING
        self.next_retry_at = time.time() + delay_seconds

    def abandon(self):
        self.status = DELIVERY_STATUS_ABANDONED

    def is_success(self) -> bool:
        return self.status == DELIVERY_STATUS_SUCCESS

    def to_dict(self) -> Dict[str, Any]:
        return {
            "log_id": self.log_id,
            "webhook_id": self.webhook_id,
            "event_id": self.event_id,
            "event_type": self.event_type,
            "tenant_id": self.tenant_id,
            "attempt_number": self.attempt_number,
            "status": self.status,
            "http_status_code": self.http_status_code,
            "error_message": self.error_message,
            "duration_ms": self.duration_ms,
            "created_at": self.created_at,
            "delivered_at": self.delivered_at,
            "next_retry_at": self.next_retry_at,
        }
