

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

BATCH_STATUS_QUEUED = "queued"
BATCH_STATUS_RUNNING = "running"
BATCH_STATUS_PARTIAL = "partial"
BATCH_STATUS_DONE = "done"
BATCH_STATUS_FAILED = "failed"

COMPLETION_HANDLER_EMAIL = "email_notify"
COMPLETION_HANDLER_OSS = "upload_to_oss"
COMPLETION_HANDLER_WEBHOOK = "webhook_callback"

ALLOWED_COMPLETION_HANDLERS = {
    COMPLETION_HANDLER_EMAIL,
    COMPLETION_HANDLER_OSS,
    COMPLETION_HANDLER_WEBHOOK,
}

@dataclass
class BatchFileInfo:
    
    file_id: str
    storage_key: str
    original_name: str
    target_format: str = "pdf"
    output_key: Optional[str] = None
    status: str = "pending"
    error: Optional[str] = None

@dataclass
class BatchJob:
    
    job_id: str
    requester_id: str
    files: List[BatchFileInfo]

    completion_handler: Optional[str] = None
    completion_options: Dict[str, Any] = field(default_factory=dict)
    status: str = BATCH_STATUS_QUEUED
    total_files: int = 0
    completed_files: int = 0
    failed_files: int = 0
    created_at: float = field(default_factory=time.time)
    started_at: Optional[float] = None
    finished_at: Optional[float] = None
    error_message: Optional[str] = None

    def __post_init__(self):
        self.total_files = len(self.files)

    def mark_running(self):
        self.status = BATCH_STATUS_RUNNING
        self.started_at = time.time()

    def mark_done(self):
        self.status = BATCH_STATUS_DONE
        self.finished_at = time.time()

    def mark_partial(self):
        self.status = BATCH_STATUS_PARTIAL
        self.finished_at = time.time()

    def mark_failed(self, error: str):
        self.status = BATCH_STATUS_FAILED
        self.error_message = error
        self.finished_at = time.time()

    def increment_completed(self):
        self.completed_files += 1

    def increment_failed(self):
        self.failed_files += 1

    def to_dict(self) -> Dict[str, Any]:
        return {
            "job_id": self.job_id,
            "requester_id": self.requester_id,
            "status": self.status,
            "total_files": self.total_files,
            "completed_files": self.completed_files,
            "failed_files": self.failed_files,
            "completion_handler": self.completion_handler,
            "created_at": self.created_at,
            "started_at": self.started_at,
            "finished_at": self.finished_at,
        }
