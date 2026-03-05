

import logging
import time
from typing import List, Optional, Dict

from app.models.delivery_log import DeliveryLog, DELIVERY_STATUS_RETRYING

logger = logging.getLogger(__name__)

_delivery_logs: Dict[str, DeliveryLog] = {}

class DeliveryLogRepository:
    

    def save(self, log: DeliveryLog) -> DeliveryLog:
        
        _delivery_logs[log.log_id] = log
        logger.debug(
            "保存推送记录, log_id=%s, status=%s, attempt=%d",
            log.log_id, log.status, log.attempt_number,
        )
        return log

    def find_by_id(self, log_id: str) -> Optional[DeliveryLog]:
        return _delivery_logs.get(log_id)

    def find_by_event_id(self, event_id: str) -> List[DeliveryLog]:
        
        return [l for l in _delivery_logs.values() if l.event_id == event_id]

    def find_by_webhook_id(
        self, webhook_id: str, limit: int = 100
    ) -> List[DeliveryLog]:
        result = [l for l in _delivery_logs.values() if l.webhook_id == webhook_id]
        result.sort(key=lambda x: x.created_at, reverse=True)
        return result[:limit]

    def find_pending_retries(self, now: Optional[float] = None) -> List[DeliveryLog]:
        if now is None:
            now = time.time()
        return [
            l for l in _delivery_logs.values()
            if l.status == DELIVERY_STATUS_RETRYING
            and l.next_retry_at is not None
            and l.next_retry_at <= now
        ]

    def find_by_tenant_and_event_type(
        self,
        tenant_id: str,
        event_type: str,
        limit: int = 200,
    ) -> List[DeliveryLog]:
        
        result = [
            l for l in _delivery_logs.values()
            if l.tenant_id == tenant_id and l.event_type == event_type
        ]
        result.sort(key=lambda x: x.created_at, reverse=True)
        return result[:limit]

    def count_by_status(self, webhook_id: str) -> Dict[str, int]:
        
        counts: Dict[str, int] = {}
        for log in _delivery_logs.values():
            if log.webhook_id == webhook_id:
                counts[log.status] = counts.get(log.status, 0) + 1
        return counts

    def delete_by_webhook_id(self, webhook_id: str) -> int:
        
        to_delete = [
            log_id for log_id, l in _delivery_logs.items()
            if l.webhook_id == webhook_id
        ]
        for log_id in to_delete:
            del _delivery_logs[log_id]
        logger.info("删除推送记录, webhook_id=%s, count=%d", webhook_id, len(to_delete))
        return len(to_delete)
