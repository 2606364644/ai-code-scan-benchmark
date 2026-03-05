

import logging
from typing import List, Optional, Dict

from app.models.webhook import WebhookConfig, WebhookDeliveryRecord, WEBHOOK_STATUS_ACTIVE

logger = logging.getLogger(__name__)

_webhook_configs: Dict[str, WebhookConfig] = {}
_delivery_records: Dict[str, WebhookDeliveryRecord] = {}

class WebhookConfigRepository:
    

    def save(self, config: WebhookConfig) -> WebhookConfig:
        
        _webhook_configs[config.webhook_id] = config
        logger.debug("保存 WebhookConfig, id=%s", config.webhook_id)
        return config

    def find_by_id(self, webhook_id: str) -> Optional[WebhookConfig]:
        
        return _webhook_configs.get(webhook_id)

    def find_by_tenant(self, tenant_id: str) -> List[WebhookConfig]:
        
        return [c for c in _webhook_configs.values() if c.tenant_id == tenant_id]

    def find_by_tenant_and_event(
        self, tenant_id: str, event_type: str
    ) -> List[WebhookConfig]:
        result = []
        for config in _webhook_configs.values():
            if config.tenant_id == tenant_id and event_type in config.event_types:
                result.append(config)
        return result

    def find_active_by_tenant_and_event(
        self, tenant_id: str, event_type: str
    ) -> List[WebhookConfig]:
        
        return [
            c for c in self.find_by_tenant_and_event(tenant_id, event_type)
            if c.status == WEBHOOK_STATUS_ACTIVE
        ]

    def disable(self, webhook_id: str) -> bool:
        
        config = _webhook_configs.get(webhook_id)
        if config:
            config.status = "disabled"
            logger.info("Webhook 已禁用, id=%s", webhook_id)
            return True
        return False

    def delete(self, webhook_id: str) -> bool:
        
        if webhook_id in _webhook_configs:
            del _webhook_configs[webhook_id]
            logger.info("Webhook 已删除, id=%s", webhook_id)
            return True
        return False

    def count_by_tenant(self, tenant_id: str) -> int:
        
        return sum(1 for c in _webhook_configs.values() if c.tenant_id == tenant_id)

class WebhookDeliveryRepository:
    

    def save(self, record: WebhookDeliveryRecord) -> WebhookDeliveryRecord:
        
        _delivery_records[record.record_id] = record
        return record

    def find_by_id(self, record_id: str) -> Optional[WebhookDeliveryRecord]:
        return _delivery_records.get(record_id)

    def find_failed_by_webhook(
        self, webhook_id: str, limit: int = 50
    ) -> List[WebhookDeliveryRecord]:
        
        failed = [
            r for r in _delivery_records.values()
            if r.webhook_id == webhook_id and not r.success
        ]
        return failed[:limit]

    def find_by_event_type(
        self, tenant_id: str, event_type: str, limit: int = 100
    ) -> List[WebhookDeliveryRecord]:
        
        result = []
        for record in _delivery_records.values():
            if record.event_type == event_type:
                result.append(record)
                if len(result) >= limit:
                    break
        return result

    def count_success_by_webhook(self, webhook_id: str) -> int:
        return sum(
            1 for r in _delivery_records.values()
            if r.webhook_id == webhook_id and r.success
        )

    def count_failed_by_webhook(self, webhook_id: str) -> int:
        return sum(
            1 for r in _delivery_records.values()
            if r.webhook_id == webhook_id and not r.success
        )
