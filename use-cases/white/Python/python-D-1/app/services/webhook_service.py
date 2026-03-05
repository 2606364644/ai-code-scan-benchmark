

import uuid
import json
import hmac
import hashlib
import logging
import time
from typing import Optional, Dict, Any

import requests
from requests.adapters import HTTPAdapter
from urllib3.util.retry import Retry

from app.models.webhook import (
    WebhookConfig,
    WebhookDeliveryRecord,
    WEBHOOK_STATUS_ACTIVE,
)
from app.utils.url_validator import validate_webhook_url

logger = logging.getLogger(__name__)

MAX_REQUEST_TIMEOUT = 15

MAX_RETRY_LIMIT = 5

def _build_http_session(timeout: int, retry_count: int) -> requests.Session:
    
    session = requests.Session()
    retry_strategy = Retry(
        total=min(retry_count, MAX_RETRY_LIMIT),
        backoff_factor=0.5,
        status_forcelist=[429, 500, 502, 503, 504],
        allowed_methods=["POST"],
    )
    adapter = HTTPAdapter(max_retries=retry_strategy)
    session.mount("https://", adapter)
    return session

def _sign_payload(payload_bytes: bytes, secret: str) -> str:
    
    return hmac.new(
        secret.encode("utf-8"),
        payload_bytes,
        hashlib.sha256,
    ).hexdigest()

class WebhookDeliveryService:
    

    def __init__(self, config_repository, delivery_repository):
        self._config_repo = config_repository
        self._delivery_repo = delivery_repository

    def _load_active_configs(self, tenant_id: str, event_type: str):
        
        configs = self._config_repo.find_by_tenant_and_event(tenant_id, event_type)
        return [c for c in configs if c.is_active()]

    def _deliver_single(
        self,
        config: WebhookConfig,
        event_type: str,
        payload: Dict[str, Any],
    ) -> WebhookDeliveryRecord:
        
        record = WebhookDeliveryRecord(
            record_id=str(uuid.uuid4()),
            webhook_id=config.webhook_id,
            event_type=event_type,
            payload=payload,
        )

        target_url = config.target_url

        valid, reason = validate_webhook_url(target_url)
        if not valid:
            logger.error(
                "Webhook URL 安全校验失败, webhook_id=%s, url=%s, reason=%s",
                config.webhook_id,
                target_url,
                reason,
            )
            record.mark_failure(f"URL 安全校验失败: {reason}")
            self._delivery_repo.save(record)
            return record

        body = {
            "event_id": record.record_id,
            "event_type": event_type,
            "tenant_id": config.tenant_id,
            "timestamp": int(time.time()),
            "data": payload,
        }
        body_bytes = json.dumps(body, ensure_ascii=False).encode("utf-8")
        signature = _sign_payload(body_bytes, config.secret_token)

        headers = {
            "Content-Type": ,
            "X-Webhook-Signature": f"sha256={signature}",
            "X-Webhook-Event": event_type,
            "X-Webhook-ID": config.webhook_id,
            **config.headers,
        }

        timeout = min(config.timeout_seconds, MAX_REQUEST_TIMEOUT)
        session = _build_http_session(timeout, config.retry_count)

        try:

            resp = session.post(
                target_url,
                data=body_bytes,
                headers=headers,
                timeout=timeout,
                allow_redirects=False,
            )
            logger.info(
                "Webhook 投递成功, webhook_id=%s, status=%d",
                config.webhook_id,
                resp.status_code,
            )
            record.mark_success(resp.status_code, resp.text[:1024])

        except requests.exceptions.Timeout:
            logger.warning("Webhook 投递超时, webhook_id=%s", config.webhook_id)
            record.mark_failure("请求超时")

        except requests.exceptions.ConnectionError as e:
            logger.warning(
                "Webhook 投递连接失败, webhook_id=%s, error=%s",
                config.webhook_id,
                str(e),
            )
            record.mark_failure(f"连接失败: {str(e)}")

        except Exception as e:
            logger.error(
                "Webhook 投递异常, webhook_id=%s, error=%s",
                config.webhook_id,
                str(e),
                exc_info=True,
            )
            record.mark_failure(f"未知异常: {str(e)}")

        self._delivery_repo.save(record)
        return record

    def dispatch_event(
        self,
        tenant_id: str,
        event_type: str,
        payload: Dict[str, Any],
    ) -> Dict[str, Any]:
        configs = self._load_active_configs(tenant_id, event_type)
        if not configs:
            logger.debug("租户 %s 无活跃 Webhook 订阅事件 %s", tenant_id, event_type)
            return {"dispatched": 0, "success": 0, "failed": 0, "records": []}

        results = []
        success_count = 0
        failed_count = 0

        for config in configs:
            record = self._deliver_single(config, event_type, payload)
            results.append(record.record_id)
            if record.success:
                success_count += 1
            else:
                failed_count += 1

        logger.info(
            "事件 %s 分发完成, tenant=%s, total=%d, success=%d, failed=%d",
            event_type,
            tenant_id,
            len(configs),
            success_count,
            failed_count,
        )
        return {
            "dispatched": len(configs),
            "success": success_count,
            "failed": failed_count,
            "records": results,
        }
