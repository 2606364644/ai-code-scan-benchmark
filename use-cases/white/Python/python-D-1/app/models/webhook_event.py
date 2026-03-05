

import time
import uuid
from dataclasses import dataclass, field
from typing import Optional, Dict, Any

from app.models.webhook import ALLOWED_EVENT_TYPES

EVENT_STATUS_PENDING = "pending"
EVENT_STATUS_PROCESSING = "processing"
EVENT_STATUS_DONE = "done"
EVENT_STATUS_FAILED = "failed"

@dataclass
class WebhookEvent:
    

    event_id: str
    event_type: str
    tenant_id: str
    source_module: str
    payload: Dict[str, Any]
    status: str = EVENT_STATUS_PENDING
    created_at: float = field(default_factory=time.time)
    processed_at: Optional[float] = None
    retry_count: int = 0
    idempotency_key: Optional[str] = None

    @classmethod
    def create(
        cls,
        event_type: str,
        tenant_id: str,
        source_module: str,
        payload: Dict[str, Any],
        idempotency_key: Optional[str] = None,
    ) -> "WebhookEvent":
        if event_type not in ALLOWED_EVENT_TYPES:
            raise ValueError(
                f"非法的事件类型: {event_type}，"
                f"允许的类型: {sorted(ALLOWED_EVENT_TYPES)}"
            )
        return cls(
            event_id=str(uuid.uuid4()),
            event_type=event_type,
            tenant_id=tenant_id,
            source_module=source_module,
            payload=payload,
            idempotency_key=idempotency_key or str(uuid.uuid4()),
        )

    def mark_processing(self):
        self.status = EVENT_STATUS_PROCESSING

    def mark_done(self):
        self.status = EVENT_STATUS_DONE
        self.processed_at = time.time()

    def mark_failed(self):
        self.status = EVENT_STATUS_FAILED
        self.retry_count += 1

    def to_dict(self) -> Dict[str, Any]:
        return {
            "event_id": self.event_id,
            "event_type": self.event_type,
            "tenant_id": self.tenant_id,
            "source_module": self.source_module,
            "status": self.status,
            "created_at": self.created_at,
            "processed_at": self.processed_at,
            "retry_count": self.retry_count,
            "idempotency_key": self.idempotency_key,
        }
