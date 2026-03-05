

import time
import uuid
from dataclasses import dataclass, field
from typing import Optional, Dict, Any

ALERT_CHANNEL_EMAIL = "email"
ALERT_CHANNEL_WEBHOOK = "webhook"
ALERT_CHANNEL_SMS = "sms"
ALERT_CHANNEL_DINGTALK = "dingtalk"

MONITOR_STATUS_ACTIVE = "active"
MONITOR_STATUS_PAUSED = "paused"
MONITOR_STATUS_STOPPED = "stopped"

@dataclass
class MonitorTask:
    
    task_id: str
    operator_id: str
    host: str
    interval_seconds: int
    ping_options: Dict[str, Any]
    alert_channel: str
    alert_target: str
    status: str = MONITOR_STATUS_ACTIVE
    consecutive_failures: int = 0
    last_run_at: Optional[float] = None
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)

    @staticmethod
    def create(
        operator_id: str,
        host: str,
        interval_seconds: int,
        ping_options: Dict[str, Any],
        alert_channel: str,
        alert_target: str,
    ) -> "MonitorTask":
        return MonitorTask(
            task_id=str(uuid.uuid4()),
            operator_id=operator_id,
            host=host,
            interval_seconds=interval_seconds,
            ping_options=ping_options,
            alert_channel=alert_channel,
            alert_target=alert_target,
        )

    def mark_run(self):
        self.last_run_at = time.time()
        self.updated_at = time.time()

    def record_failure(self):
        self.consecutive_failures += 1
        self.updated_at = time.time()

    def record_success(self):
        self.consecutive_failures = 0
        self.updated_at = time.time()

    def stop(self):
        self.status = MONITOR_STATUS_STOPPED
        self.updated_at = time.time()

    def pause(self):
        self.status = MONITOR_STATUS_PAUSED
        self.updated_at = time.time()

    def resume(self):
        self.status = MONITOR_STATUS_ACTIVE
        self.updated_at = time.time()

    @property
    def is_active(self) -> bool:
        return self.status == MONITOR_STATUS_ACTIVE

    def to_dict(self) -> Dict[str, Any]:
        return {
            "task_id": self.task_id,
            "operator_id": self.operator_id,
            "host": self.host,
            "interval_seconds": self.interval_seconds,
            "ping_options": self.ping_options,
            "alert_channel": self.alert_channel,
            "status": self.status,
            "consecutive_failures": self.consecutive_failures,
            "last_run_at": self.last_run_at,
            "created_at": self.created_at,
        }
