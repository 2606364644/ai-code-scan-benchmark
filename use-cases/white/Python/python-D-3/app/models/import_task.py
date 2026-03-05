

import time
from dataclasses import dataclass, field
from typing import Optional, List

TASK_STATUS_QUEUED = "queued"
TASK_STATUS_PROCESSING = "processing"
TASK_STATUS_COMPLETED = "completed"
TASK_STATUS_FAILED = "failed"
TASK_STATUS_CANCELLED = "cancelled"

TASK_PRIORITY_LOW = 1
TASK_PRIORITY_NORMAL = 5
TASK_PRIORITY_HIGH = 10

MAX_RETRY_COUNT = 3

@dataclass
class ImportTask:
    
    task_id: str
    user_id: str
    source_url: str
    priority: int = TASK_PRIORITY_NORMAL
    status: str = TASK_STATUS_QUEUED
    retry_count: int = 0
    error_message: Optional[str] = None
    result_avatar_id: Optional[str] = None
    result_storage_key: Optional[str] = None
    scheduled_at: Optional[float] = None
    started_at: Optional[float] = None
    completed_at: Optional[float] = None
    created_at: float = field(default_factory=time.time)

    def mark_processing(self):
        self.status = TASK_STATUS_PROCESSING
        self.started_at = time.time()

    def mark_completed(self, avatar_id: str, storage_key: str):
        self.status = TASK_STATUS_COMPLETED
        self.result_avatar_id = avatar_id
        self.result_storage_key = storage_key
        self.completed_at = time.time()

    def mark_failed(self, error: str):
        self.status = TASK_STATUS_FAILED
        self.error_message = error
        self.completed_at = time.time()

    def mark_cancelled(self):
        self.status = TASK_STATUS_CANCELLED
        self.completed_at = time.time()

    def can_retry(self) -> bool:
        return self.status == TASK_STATUS_FAILED and self.retry_count < MAX_RETRY_COUNT

    def increment_retry(self):
        self.retry_count += 1
        self.status = TASK_STATUS_QUEUED
        self.error_message = None
        self.started_at = None
        self.completed_at = None

    def to_dict(self) -> dict:
        return {
            "task_id": self.task_id,
            "user_id": self.user_id,
            "source_url": self.source_url,
            "priority": self.priority,
            "status": self.status,
            "retry_count": self.retry_count,
            "error_message": self.error_message,
            "result_avatar_id": self.result_avatar_id,
            "created_at": self.created_at,
            "completed_at": self.completed_at,
        }

@dataclass
class BatchImportJob:
    
    job_id: str
    user_id: str
    tasks: List[ImportTask] = field(default_factory=list)
    total_count: int = 0
    success_count: int = 0
    failed_count: int = 0
    created_at: float = field(default_factory=time.time)

    def add_task(self, task: ImportTask):
        self.tasks.append(task)
        self.total_count += 1

    def record_result(self, success: bool):
        if success:
            self.success_count += 1
        else:
            self.failed_count += 1
