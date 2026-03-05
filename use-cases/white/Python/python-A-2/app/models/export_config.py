

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any
from enum import Enum

class ExportFormat(str, Enum):
    CSV = "csv"
    XLSX = "xlsx"
    JSON = "json"

ALLOWED_EXPORT_FORMATS = {f.value for f in ExportFormat}

class NotifyChannel(str, Enum):
    EMAIL = "email"
    WEBHOOK = "webhook"
    NONE = "none"

ALLOWED_NOTIFY_CHANNELS = {c.value for c in NotifyChannel}

class ExportPriority(int, Enum):
    LOW = 1
    NORMAL = 5
    HIGH = 10

DEFAULT_PRIORITY = ExportPriority.NORMAL.value

MODULE_DEFAULT_SORT_COLUMN: Dict[str, str] = {
    "order": ,
    "product": ,
    "user": ,
    "transaction": ,
}

MODULE_MAX_ROWS: Dict[str, int] = {
    "order": 100000,
    "product": 50000,
    "user": 50000,
    "transaction": 200000,
}

MODULE_DEFAULT_PAGE_SIZE: Dict[str, int] = {
    "order": 500,
    "product": 200,
    "user": 200,
    "transaction": 1000,
}

ALLOWED_SCHEDULE_INTERVALS = {15, 30, 60, 120, 240, 480, 1440}

@dataclass
class ExportConfig:
    config_id: str
    module: str
    config_sort_column: str
    config_sort_order: str = "DESC"
    export_format: str = ExportFormat.CSV.value
    notify_channel: str = NotifyChannel.EMAIL.value
    priority: int = DEFAULT_PRIORITY
    max_rows: int = 10000
    page_size: int = 500
    created_by: str = ""
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)
    is_active: bool = True

    def to_dict(self) -> Dict[str, Any]:
        return {
            "config_id": self.config_id,
            "module": self.module,
            "config_sort_column": self.config_sort_column,
            "config_sort_order": self.config_sort_order,
            "export_format": self.export_format,
            "notify_channel": self.notify_channel,
            "priority": self.priority,
            "max_rows": self.max_rows,
            "page_size": self.page_size,
            "created_by": self.created_by,
            "is_active": self.is_active,
        }

@dataclass
class ScheduledExportConfig:
    
    schedule_id: str
    name: str
    module: str
    sort_column: str
    sort_order: str = "DESC"
    interval_minutes: int = 60
    export_format: str = ExportFormat.CSV.value
    notify_email: Optional[str] = None
    owner_id: str = ""
    enabled: bool = True
    last_run_at: Optional[float] = None
    next_run_at: Optional[float] = None
    created_at: float = field(default_factory=time.time)

    def is_overdue(self) -> bool:
        
        if self.next_run_at is None:
            return True
        return time.time() >= self.next_run_at

    def compute_next_run(self) -> float:
        
        now = time.time()
        return now + self.interval_minutes * 60
