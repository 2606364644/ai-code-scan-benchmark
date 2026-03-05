

import logging
from typing import Dict, Any, List, Optional
from dataclasses import dataclass

from app.models.reconcile import ReconcileResult

logger = logging.getLogger(__name__)

ALLOWED_CHANNELS = {"email", "webhook", "internal_message"}

@dataclass
class NotificationConfig:
    
    channel: str
    recipients: List[str]
    template: str = "default"
    enabled: bool = True

@dataclass
class NotificationRecord:
    
    channel: str
    recipient: str
    success: bool
    message: str = ""

class NotificationService:
    

    def __init__(self, configs: Optional[List[NotificationConfig]] = None):
        self._configs = configs or []

    def notify_reconcile_result(
        self,
        result: ReconcileResult,
        operator_id: str = "",
    ) -> List[NotificationRecord]:
        if not self._configs:
            logger.info("无通知配置，跳过通知: operator=%s", operator_id)
            return []

        records = []
        summary = self._build_summary(result)

        for cfg in self._configs:
            if not cfg.enabled:
                continue
            if cfg.channel not in ALLOWED_CHANNELS:
                logger.warning("跳过非法通知渠道: %r", cfg.channel)
                continue

            for recipient in cfg.recipients:
                rec = self._dispatch(cfg.channel, recipient, summary)
                records.append(rec)

        logger.info(
            "通知发送完成: operator=%s, total=%d, success=%d",
            operator_id,
            len(records),
            sum(1 for r in records if r.success),
        )
        return records

    def _build_summary(self, result: ReconcileResult) -> Dict[str, Any]:
        
        return {
            "reconcile_type": result.reconcile_type,
            "year_range": f"{result.year_from}-{result.year_to}",
            "total_orders": result.total_orders,
            "total_amount": result.total_amount,
            "diff_count": result.diff_count,
            "diff_amount": result.diff_amount,
            "errors": result.errors,
        }

    def _dispatch(
        self,
        channel: str,
        recipient: str,
        summary: Dict[str, Any],
    ) -> NotificationRecord:
        
        try:
            if channel == "email":
                return self._send_email(recipient, summary)
            elif channel == "webhook":
                return self._send_webhook(recipient, summary)
            else:
                return self._send_internal(recipient, summary)
        except Exception as exc:
            logger.error("通知发送失败: channel=%s, recipient=%s, error=%s",
                         channel, recipient, exc)
            return NotificationRecord(
                channel=channel, recipient=recipient,
                success=False, message=str(exc),
            )

    def _send_email(self, recipient: str, summary: Dict[str, Any]) -> NotificationRecord:
        logger.info("[模拟] 发送邮件通知: to=%s", recipient)
        return NotificationRecord(channel="email", recipient=recipient, success=True)

    def _send_webhook(self, url: str, summary: Dict[str, Any]) -> NotificationRecord:
        logger.info("[模拟] 发送 Webhook 通知: url=%s", url)
        return NotificationRecord(channel="webhook", recipient=url, success=True)

    def _send_internal(self, recipient: str, summary: Dict[str, Any]) -> NotificationRecord:
        logger.info("[模拟] 发送站内消息: to=%s", recipient)
        return NotificationRecord(channel="internal_message", recipient=recipient, success=True)
