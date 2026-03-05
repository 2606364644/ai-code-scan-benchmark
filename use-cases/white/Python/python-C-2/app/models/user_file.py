

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict

FILE_TYPE_DOCUMENT = "document"
FILE_TYPE_IMAGE = "image"
FILE_TYPE_SPREADSHEET = "spreadsheet"
FILE_TYPE_ARCHIVE = "archive"
FILE_TYPE_OTHER = "other"

UPLOAD_STATUS_PENDING = "pending"
UPLOAD_STATUS_COMPLETE = "complete"
UPLOAD_STATUS_FAILED = "failed"

ALLOWED_FILE_EXTENSIONS: Dict[str, str] = {
    ".jpg": ,
    ".jpeg": ,
    ".png": ,
    ".gif": ,
    ".pdf": ,
    ".docx": ,
    ".xlsx": ,
    ".pptx": ,
    ".txt": ,
    ".csv": ,
    ".zip": ,
    ".tar": ,
}

MAX_FILE_SIZE_BYTES = 200 * 1024 * 1024
MAX_FILES_PER_USER = 1000
MAX_STORAGE_BYTES_PER_USER = 5 * 1024 * 1024 * 1024

@dataclass
class UserFileRecord:
    
    file_id: str
    owner_id: str
    original_name: str
    storage_key: str
    file_size: int
    content_type: str
    file_type: str
    parent_folder_id: Optional[str] = None
    description: Optional[str] = None
    tags: List[str] = field(default_factory=list)
    status: str = UPLOAD_STATUS_PENDING
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)
    deleted_at: Optional[float] = None
    is_shared: bool = False
    share_token: Optional[str] = None

    def is_accessible(self, requester_id: str) -> bool:
        if self.deleted_at is not None:
            return False
        return self.owner_id == requester_id or self.is_shared

    def soft_delete(self):
        self.deleted_at = time.time()
        self.updated_at = time.time()
