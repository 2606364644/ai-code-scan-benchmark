

import time
import uuid
from dataclasses import dataclass, field
from typing import Optional, Dict, Any, List

TASK_STATUS_PENDING = "pending"
TASK_STATUS_QUEUED = "queued"
TASK_STATUS_RUNNING = "running"
TASK_STATUS_DONE = "done"
TASK_STATUS_FAILED = "failed"
TASK_STATUS_CANCELLED = "cancelled"
TASK_STATUS_NOTIFIED = "notified"

TERMINAL_STATUSES = {TASK_STATUS_DONE, TASK_STATUS_FAILED, TASK_STATUS_CANCELLED}
ACTIVE_STATUSES = {TASK_STATUS_PENDING, TASK_STATUS_QUEUED, TASK_STATUS_RUNNING}

@dataclass
class ExportTaskRecord:
    task_id: str = field(default_factory=lambda: str(uuid.uuid4()))
    requester_id: str = ""
    module: str = ""
    sort_column: str = ""
    sort_order: str = "DESC"
    export_format: str = "csv"
    status: str = TASK_STATUS_PENDING
    priority: int = 5
    total_rows: Optional[int] = None
    processed_rows: int = 0
    storage_key: Optional[str] = None
    error_message: Optional[str] = None
    schedule_id: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    started_at: Optional[float] = None
    completed_at: Optional[float] = None
    notified_at: Optional[float] = None

    def is_terminal(self) -> bool:
        return self.status in TERMINAL_STATUSES

    def is_active(self) -> bool:
        return self.status in ACTIVE_STATUSES

    def duration_seconds(self) -> Optional[float]:
        
        if self.started_at is None:
            return None
        end = self.completed_at or time.time()
        return round(end - self.started_at, 2)

    def progress_percent(self) -> int:
        
        if self.status == TASK_STATUS_DONE:
            return 100
        if self.total_rows is None or self.total_rows == 0:
            return 0
        return min(int(self.processed_rows / self.total_rows * 100), 99)

    def to_dict(self) -> Dict[str, Any]:
        return {
            "task_id": self.task_id,
            "requester_id": self.requester_id,
            "module": self.module,
            "sort_column": self.sort_column,
            "sort_order": self.sort_order,
            "export_format": self.export_format,
            "status": self.status,
            "priority": self.priority,
            "total_rows": self.total_rows,
            "processed_rows": self.processed_rows,
            "storage_key": self.storage_key,
            "error_message": self.error_message,
            "schedule_id": self.schedule_id,
            "created_at": self.created_at,
            "started_at": self.started_at,
            "completed_at": self.completed_at,
            "notified_at": self.notified_at,
            "duration_seconds": self.duration_seconds(),
            "progress_percent": self.progress_percent(),
        }

@dataclass
class TaskProgressEvent:
    
    task_id: str
    status: str
    processed_rows: int
    total_rows: Optional[int]
    message: str = ""
    timestamp: float = field(default_factory=time.time)

def build_task_summary(tasks: List[ExportTaskRecord]) -> Dict[str, Any]:
    
    summary: Dict[str, int] = {
        TASK_STATUS_PENDING: 0,
        TASK_STATUS_QUEUED: 0,
        TASK_STATUS_RUNNING: 0,
        TASK_STATUS_DONE: 0,
        TASK_STATUS_FAILED: 0,
        TASK_STATUS_CANCELLED: 0,
        TASK_STATUS_NOTIFIED: 0,
    }
    total_rows_exported = 0
    for t in tasks:
        if t.status in summary:
            summary[t.status] += 1
        if t.status in (TASK_STATUS_DONE, TASK_STATUS_NOTIFIED) and t.total_rows:
            total_rows_exported += t.total_rows

    return {
        "total_tasks": len(tasks),
        "status_breakdown": summary,
        "total_rows_exported": total_rows_exported,
    }
