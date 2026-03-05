

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict

REGISTERED_SERVICES = {
    "api-gateway",
    "user-service",
    "order-service",
    "payment-service",
    "notification-service",
    "report-service",
    "auth-service",
}

LOG_LEVEL_INFO = "info"
LOG_LEVEL_WARN = "warn"
LOG_LEVEL_ERROR = "error"
LOG_LEVEL_DEBUG = "debug"

ALLOWED_LOG_LEVELS = {LOG_LEVEL_INFO, LOG_LEVEL_WARN, LOG_LEVEL_ERROR, LOG_LEVEL_DEBUG}

MAX_LINES_PER_REQUEST = 5000

MAX_LOG_FILE_SIZE = 500 * 1024 * 1024

@dataclass
class LogQueryRequest:
    
    service_name: str
    log_date: str
    log_level: Optional[str] = None
    keyword: Optional[str] = None
    start_line: int = 0
    max_lines: int = 100
    reverse_order: bool = False
    operator_id: str = ""

@dataclass
class LogQueryResult:
    
    service_name: str
    log_date: str
    total_lines: int
    returned_lines: int
    lines: List[str]
    has_more: bool
    file_size_bytes: Optional[int] = None
    queried_at: float = field(default_factory=time.time)
