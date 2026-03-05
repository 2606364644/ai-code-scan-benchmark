

import time
from dataclasses import dataclass, field
from typing import Optional

ALLOWED_ARCHIVE_FORMATS = {"gzip", "bzip2", "xz", "zip"}

ARCHIVE_STATUS_PENDING = "pending"
ARCHIVE_STATUS_RUNNING = "running"
ARCHIVE_STATUS_DONE = "done"
ARCHIVE_STATUS_FAILED = "failed"

VALID_ARCHIVE_STATUSES = {
    ARCHIVE_STATUS_PENDING,
    ARCHIVE_STATUS_RUNNING,
    ARCHIVE_STATUS_DONE,
    ARCHIVE_STATUS_FAILED,
}

@dataclass
class ArchiveTask:
    task_id: str
    service_name: str
    start_date: str
    end_date: str
    archive_format: str
    created_by: str
    status: str = ARCHIVE_STATUS_PENDING
    created_at: float = field(default_factory=time.time)
    completed_at: Optional[float] = None
    output_path: Optional[str] = None
    error_message: Optional[str] = None

    def is_valid_format(self) -> bool:
        return self.archive_format in ALLOWED_ARCHIVE_FORMATS

    def is_valid_status(self) -> bool:
        return self.status in VALID_ARCHIVE_STATUSES

@dataclass
class ArchiveRecord:
    record_id: str
    task_id: str
    service_name: str
    archive_date: str
    archive_format: str
    file_size_bytes: int
    archive_path: str
    created_at: float = field(default_factory=time.time)
    created_by: str = ""

    def to_dict(self) -> dict:
        return {
            "record_id": self.record_id,
            "task_id": self.task_id,
            "service_name": self.service_name,
            "archive_date": self.archive_date,
            "archive_format": self.archive_format,
            "file_size_bytes": self.file_size_bytes,
            "created_at": self.created_at,
            "created_by": self.created_by,
        }

@dataclass
class ArchiveListQuery:
    
    service_name: Optional[str] = None
    start_date: Optional[str] = None
    end_date: Optional[str] = None
    page: int = 1
    page_size: int = 20
    operator_id: str = ""
