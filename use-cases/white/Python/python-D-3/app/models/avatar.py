

import time
from dataclasses import dataclass, field
from typing import Optional

AVATAR_SOURCE_UPLOAD = "upload"
AVATAR_SOURCE_IMPORT = "import"
AVATAR_SOURCE_GENERATED = "generated"

AVATAR_STATUS_PENDING = "pending"
AVATAR_STATUS_PROCESSING = "processing"
AVATAR_STATUS_ACTIVE = "active"
AVATAR_STATUS_FAILED = "failed"

ALLOWED_IMAGE_MIME_TYPES = {
    "image/jpeg",
    "image/png",
    "image/gif",
    "image/webp",
}

MAX_AVATAR_SIZE_BYTES = 10 * 1024 * 1024

@dataclass
class AvatarImportTask:
    
    task_id: str
    user_id: str
    source_url: str
    source_type: str = AVATAR_SOURCE_IMPORT
    status: str = AVATAR_STATUS_PENDING
    storage_key: Optional[str] = None
    content_type: Optional[str] = None
    file_size: Optional[int] = None
    error_message: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    completed_at: Optional[float] = None
    retry_count: int = 0

    def mark_processing(self):
        self.status = AVATAR_STATUS_PROCESSING

    def mark_success(self, storage_key: str, content_type: str, file_size: int):
        self.status = AVATAR_STATUS_ACTIVE
        self.storage_key = storage_key
        self.content_type = content_type
        self.file_size = file_size
        self.completed_at = time.time()

    def mark_failed(self, error: str):
        self.status = AVATAR_STATUS_FAILED
        self.error_message = error
        self.completed_at = time.time()

@dataclass
class UserAvatar:
    
    avatar_id: str
    user_id: str
    storage_key: str
    content_type: str
    file_size: int
    source_type: str
    width: Optional[int] = None
    height: Optional[int] = None
    is_active: bool = True
    created_at: float = field(default_factory=time.time)
