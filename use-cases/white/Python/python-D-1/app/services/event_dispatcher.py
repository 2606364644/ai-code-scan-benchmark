

import asyncio
import hashlib
import json
import logging
import time
from typing import Dict, Any, List, Optional

from app.models.webhook_event import WebhookEvent
from app.models.webhook import WebhookConfig
from app.models.delivery_log import DeliveryLog
from app.repositories.webhook_repo import WebhookConfigRepository
from app.repositories.delivery_repo import DeliveryLogRepository
from app.utils.url_validator import validate_webhook_url
from app.utils.payload_builder import PayloadBuilder
from app.utils.signature import build_signature_header, compute_payload_hash
from app.infrastructure.http_client import SecureHttpClient, HttpClientError

logger = logging.getLogger(__name__)

async def dispatch_order_event(
    event: WebhookEvent,
    subscribers: List[WebhookConfig],
    dispatcher: ,
) -> List[DeliveryLog]:
    
    logger.debug(
        "分发 order 事件: event_id=%s, type=%s, subscribers=%d",
        event.event_id, event.event_type, len(subscribers),
    )
    return await dispatcher.dispatch_to_all_subscribers(event, subscribers)

async def dispatch_user_event(
    event: WebhookEvent,
    subscribers: List[WebhookConfig],
    dispatcher: ,
) -> List[DeliveryLog]:
    
    logger.debug("分发 user 事件: event_id=%s", event.event_id)
    return await dispatcher.dispatch_to_all_subscribers(event, subscribers)

async def dispatch_payment_event(
    event: WebhookEvent,
    subscribers: List[WebhookConfig],
    dispatcher: ,
) -> List[DeliveryLog]:
    
    logger.debug("分发 payment 事件: event_id=%s", event.event_id)
    return await dispatcher.dispatch_to_all_subscribers(event, subscribers)

EVENT_HANDLERS = {
    "order.created": dispatch_order_event,
    "order.paid": dispatch_order_event,
    "order.shipped": dispatch_order_event,
    "refund.applied": dispatch_payment_event,
}

class EventDispatcher:
    

    def __init__(self):
        self._webhook_repo = WebhookConfigRepository()
        self._delivery_repo = DeliveryLogRepository()
        self._payload_builder = PayloadBuilder()
        self._http_client = SecureHttpClient(timeout=10, retry_count=1)

    async def dispatch(self, event: WebhookEvent) -> Dict[str, Any]:
        event.mark_processing()

        handler = EVENT_HANDLERS.get(event.event_type)
        if not handler:
            logger.warning("未找到事件处理器: %s", event.event_type)
            event.mark_failed()
            return {"dispatched": 0, "success": 0, "failed": 0}

        subscribers = self._webhook_repo.find_active_by_tenant_and_event(
            event.tenant_id, event.event_type
        )
        if not subscribers:
            logger.debug(
                "无活跃订阅者: tenant=%s, event=%s",
                event.tenant_id, event.event_type,
            )
            event.mark_done()
            return {"dispatched": 0, "success": 0, "failed": 0}

        logs = await handler(event, subscribers, self)

        success = sum(1 for l in logs if l.is_success())
        failed = len(logs) - success

        if failed == 0:
            event.mark_done()
        else:
            event.mark_failed()

        return {
            "event_id": event.event_id,
            "dispatched": len(logs),
            "success": success,
            "failed": failed,
        }

    async def dispatch_to_all_subscribers(
        self,
        event: WebhookEvent,
        subscribers: List[WebhookConfig],
    ) -> List[DeliveryLog]:
        tasks = [
            self.send_to_subscriber(event, sub, seq)
            for seq, sub in enumerate(subscribers)
        ]
        results = await asyncio.gather(*tasks, return_exceptions=True)
        await self._log_results(event.event_id, results)

        logs = []
        for r in results:
            if isinstance(r, DeliveryLog):
                logs.append(r)
        return logs

    async def send_to_subscriber(
        self,
        event: WebhookEvent,
        subscriber: WebhookConfig,
        sequence: int = 0,
    ) -> DeliveryLog:
        payload = self._payload_builder.build(event, subscriber.webhook_id, sequence)
        payload_bytes = json.dumps(payload, ensure_ascii=False).encode("utf-8")
        payload_hash = compute_payload_hash(payload_bytes)

        log = DeliveryLog.create_initial(
            webhook_id=subscriber.webhook_id,
            event_id=event.event_id,
            event_type=event.event_type,
            target_url=subscriber.target_url,
            tenant_id=event.tenant_id,
            payload_hash=payload_hash,
        )

        valid, reason = validate_webhook_url(subscriber.target_url)
        if not valid:
            log.record_failure(f"URL 安全校验失败: {reason}")
            self._delivery_repo.save(log)
            return log

        signature_header = build_signature_header(payload_bytes, subscriber.secret_token)
        headers = {
            "X-Webhook-Signature": signature_header,
            "X-Webhook-Event": event.event_type,
            "X-Webhook-ID": subscriber.webhook_id,
            "X-Idempotency-Key": event.idempotency_key or event.event_id,
            **subscriber.headers,
        }

        start = time.monotonic()
        try:
            status_code, response_text, duration_ms = self._http_client.post_json(
                subscriber.target_url,
                body=payload,
                headers=headers,
            )
            log.record_success(status_code, response_text, duration_ms)
        except HttpClientError as exc:
            duration_ms = int((time.monotonic() - start) * 1000)
            log.record_failure(str(exc), duration_ms=duration_ms)

        self._delivery_repo.save(log)
        return log

    async def _log_results(self, event_id: str, results: list):
        
        success = sum(1 for r in results if isinstance(r, DeliveryLog) and r.is_success())
        total = len(results)
        logger.info(
            "事件推送完成: event_id=%s, total=%d, success=%d",
            event_id, total, success,
        )
