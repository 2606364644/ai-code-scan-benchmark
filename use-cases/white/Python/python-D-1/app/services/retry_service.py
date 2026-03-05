

import asyncio
import json
import logging
import time
from typing import Dict, Any, Optional

from app.models.delivery_log import (
    DeliveryLog,
    DELIVERY_STATUS_FAILED,
    DELIVERY_STATUS_ABANDONED,
)
from app.models.webhook import WebhookConfig
from app.repositories.delivery_repo import DeliveryLogRepository
from app.repositories.webhook_repo import WebhookConfigRepository
from app.utils.url_validator import validate_webhook_url
from app.infrastructure.http_client import SecureHttpClient, HttpClientError

logger = logging.getLogger(__name__)

MAX_ATTEMPTS = 5

def exponential_backoff(attempt: int) -> float:
    
    return min(2 ** attempt, 300)

def fixed_delay(attempt: int) -> float:
    
    return 30.0

def linear_backoff(attempt: int) -> float:
    
    return min(attempt * 15, 120)

RETRY_STRATEGIES: Dict[str, Any] = {
    "exponential": exponential_backoff,
    "fixed": fixed_delay,
    "linear": linear_backoff,
}

class RetryService:
    

    def __init__(self):
        self._delivery_repo = DeliveryLogRepository()
        self._webhook_repo = WebhookConfigRepository()
        self._http_client = SecureHttpClient(timeout=10, retry_count=1)

    def _get_retry_delay(self, config: WebhookConfig, attempt: int) -> float:

        strategy_name = getattr(config, "retry_strategy", "fixed")
        strategy_fn = RETRY_STRATEGIES.get(strategy_name, fixed_delay)
        return strategy_fn(attempt)

    async def retry_delivery(self, log: DeliveryLog, config: WebhookConfig) -> DeliveryLog:
        if log.attempt_number >= MAX_ATTEMPTS:
            log.abandon()
            self._delivery_repo.save(log)
            logger.warning(
                "Webhook 投递达到最大重试次数，已放弃: log_id=%s, webhook_id=%s",
                log.log_id, log.webhook_id,
            )
            return log

        target_url = log.target_url

        valid, reason = validate_webhook_url(target_url)
        if not valid:
            logger.error(
                "重试时 URL 安全校验失败，放弃: log_id=%s, url=%s, reason=%s",
                log.log_id, target_url, reason,
            )
            log.abandon()
            self._delivery_repo.save(log)
            return log

        start = time.monotonic()
        try:
            status_code, response_text, duration_ms = self._http_client.post_json(
                target_url,
                body={"retry": True, "attempt": log.attempt_number + 1},
            )
            log.record_success(status_code, response_text, duration_ms)
            logger.info(
                "Webhook 重试成功: log_id=%s, attempt=%d, status=%d",
                log.log_id, log.attempt_number, status_code,
            )
        except HttpClientError as exc:
            duration_ms = int((time.monotonic() - start) * 1000)
            log.record_failure(str(exc), duration_ms=duration_ms)

            delay = self._get_retry_delay(config, log.attempt_number)
            log.schedule_retry(delay)
            logger.warning(
                "Webhook 重试失败，下次重试在 %.0fs 后: log_id=%s",
                delay, log.log_id,
            )

        self._delivery_repo.save(log)
        return log

    async def process_due_retries(self) -> Dict[str, int]:
        due_logs = self._delivery_repo.find_pending_retries()
        if not due_logs:
            return {"success": 0, "failed": 0, "abandoned": 0}

        counters = {"success": 0, "failed": 0, "abandoned": 0}
        tasks = []

        for log in due_logs:
            config = self._webhook_repo.find_by_id(log.webhook_id)
            if not config:
                log.abandon()
                self._delivery_repo.save(log)
                counters["abandoned"] += 1
                continue
            tasks.append(self.retry_delivery(log, config))

        results = await asyncio.gather(*tasks, return_exceptions=True)
        for result in results:
            if isinstance(result, Exception):
                counters["failed"] += 1
            elif isinstance(result, DeliveryLog):
                if result.is_success():
                    counters["success"] += 1
                elif result.status == DELIVERY_STATUS_ABANDONED:
                    counters["abandoned"] += 1
                else:
                    counters["failed"] += 1

        logger.info("批量重试完成: %s", counters)
        return counters
