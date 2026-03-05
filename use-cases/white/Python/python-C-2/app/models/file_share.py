

import time
import uuid
from dataclasses import dataclass, field
from typing import Optional

SHARE_STATUS_ACTIVE = "active"
SHARE_STATUS_EXPIRED = "expired"
SHARE_STATUS_REVOKED = "revoked"

DEFAULT_SHARE_TTL_SECONDS = 7 * 24 * 3600

MAX_ACCESS_COUNT_UNLIMITED = 0

@dataclass
class FileShareRecord:
    
    share_id: str
    file_id: str
    owner_id: str
    share_token: str
    expire_at: float
    max_access_count: int = MAX_ACCESS_COUNT_UNLIMITED
    access_count: int = 0
    allow_download: bool = True
    password_hash: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    revoked_at: Optional[float] = None
    note: Optional[str] = None

    @property
    def status(self) -> str:
        if self.revoked_at is not None:
            return SHARE_STATUS_REVOKED
        if time.time() > self.expire_at:
            return SHARE_STATUS_EXPIRED
        if self.max_access_count > 0 and self.access_count >= self.max_access_count:
            return SHARE_STATUS_EXPIRED
        return SHARE_STATUS_ACTIVE

    @property
    def is_active(self) -> bool:
        return self.status == SHARE_STATUS_ACTIVE

    def revoke(self):
        self.revoked_at = time.time()

    def record_access(self):
        self.access_count += 1

    def to_dict(self) -> dict:
        return {
            "share_id": self.share_id,
            "file_id": self.file_id,
            "share_token": self.share_token,
            "expire_at": self.expire_at,
            "max_access_count": self.max_access_count,
            "access_count": self.access_count,
            "allow_download": self.allow_download,
            "status": self.status,
            "created_at": self.created_at,
            "note": self.note,
        }

def create_share_record(
    file_id: str,
    owner_id: str,
    ttl_seconds: int = DEFAULT_SHARE_TTL_SECONDS,
    max_access_count: int = MAX_ACCESS_COUNT_UNLIMITED,
    allow_download: bool = True,
    note: Optional[str] = None,
) -> FileShareRecord:
    return FileShareRecord(
        share_id=str(uuid.uuid4()),
        file_id=file_id,
        owner_id=owner_id,
        share_token=str(uuid.uuid4()).replace("-", ""),
        expire_at=time.time() + ttl_seconds,
        max_access_count=max_access_count,
        allow_download=allow_download,
        note=note[:200] if note else None,
    )
