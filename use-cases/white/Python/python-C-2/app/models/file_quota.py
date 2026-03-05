

import time
from dataclasses import dataclass, field
from typing import Optional

DEFAULT_FILE_COUNT_LIMIT = 1000
DEFAULT_STORAGE_BYTES_LIMIT = 5 * 1024 * 1024 * 1024

MAX_STORAGE_BYTES_CEILING = 100 * 1024 * 1024 * 1024
MAX_FILE_COUNT_CEILING = 50000

@dataclass
class UserQuotaRecord:
    
    user_id: str
    storage_bytes_limit: int = DEFAULT_STORAGE_BYTES_LIMIT
    file_count_limit: int = DEFAULT_FILE_COUNT_LIMIT
    used_bytes: int = 0
    used_file_count: int = 0
    created_at: float = field(default_factory=time.time)
    updated_at: float = field(default_factory=time.time)
    last_reset_at: Optional[float] = None

    @property
    def available_bytes(self) -> int:
        return max(0, self.storage_bytes_limit - self.used_bytes)

    @property
    def available_file_count(self) -> int:
        return max(0, self.file_count_limit - self.used_file_count)

    @property
    def bytes_usage_percent(self) -> float:
        if self.storage_bytes_limit == 0:
            return 100.0
        return round(self.used_bytes / self.storage_bytes_limit * 100, 2)

    def can_upload(self, file_size: int) -> bool:
        if self.used_file_count >= self.file_count_limit:
            return False
        if self.used_bytes + file_size > self.storage_bytes_limit:
            return False
        return True

    def add_usage(self, file_size: int):
        self.used_bytes += file_size
        self.used_file_count += 1
        self.updated_at = time.time()

    def remove_usage(self, file_size: int):
        self.used_bytes = max(0, self.used_bytes - file_size)
        self.used_file_count = max(0, self.used_file_count - 1)
        self.updated_at = time.time()

    def to_dict(self) -> dict:
        return {
            "user_id": self.user_id,
            "storage_bytes_limit": self.storage_bytes_limit,
            "file_count_limit": self.file_count_limit,
            "used_bytes": self.used_bytes,
            "used_file_count": self.used_file_count,
            "available_bytes": self.available_bytes,
            "available_file_count": self.available_file_count,
            "bytes_usage_percent": self.bytes_usage_percent,
        }

@dataclass
class QuotaAdjustmentRecord:
    
    adjustment_id: str
    user_id: str
    admin_id: str
    old_bytes_limit: int
    new_bytes_limit: int
    old_file_count_limit: int
    new_file_count_limit: int
    reason: str
    created_at: float = field(default_factory=time.time)
