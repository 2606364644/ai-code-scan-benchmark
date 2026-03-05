

import time
from dataclasses import dataclass, field
from typing import Optional

STORAGE_BACKEND_LOCAL = "local"
STORAGE_BACKEND_S3 = "s3"
STORAGE_BACKEND_OSS = "oss"

ALLOWED_STORAGE_BACKENDS = {
    STORAGE_BACKEND_LOCAL,
    STORAGE_BACKEND_S3,
    STORAGE_BACKEND_OSS,
}

ACCESS_PRIVATE = "private"
ACCESS_PUBLIC_READ = "public-read"

@dataclass
class StorageInfo:
    
    storage_key: str
    bucket: str
    backend: str
    size_bytes: int
    content_type: str
    etag: Optional[str] = None
    access: str = ACCESS_PRIVATE
    region: Optional[str] = None
    created_at: float = field(default_factory=time.time)
    expires_at: Optional[float] = None

    @property
    def is_expired(self) -> bool:
        if self.expires_at is None:
            return False
        return time.time() > self.expires_at

    def to_dict(self) -> dict:
        return {
            "storage_key": self.storage_key,
            "bucket": self.bucket,
            "backend": self.backend,
            "size_bytes": self.size_bytes,
            "content_type": self.content_type,
            "etag": self.etag,
            "access": self.access,
            "region": self.region,
            "created_at": self.created_at,
            "expires_at": self.expires_at,
        }

@dataclass
class MediaFileInfo:
    
    file_id: str
    owner_user_id: str
    original_filename: str
    storage_info: StorageInfo
    duration_seconds: Optional[float] = None
    width: Optional[int] = None
    height: Optional[int] = None
    frame_rate: Optional[float] = None
    video_codec: Optional[str] = None
    audio_codec: Optional[str] = None
    bit_rate: Optional[int] = None
    created_at: float = field(default_factory=time.time)

    @property
    def resolution_label(self) -> Optional[str]:
        
        if self.height is None:
            return None
        for label, height in [("2160p", 2160), ("1080p", 1080), ("720p", 720),
                               ("480p", 480), ("360p", 360)]:
            if self.height >= height:
                return label
        return "low"

    def to_dict(self) -> dict:
        return {
            "file_id": self.file_id,
            "owner_user_id": self.owner_user_id,
            "original_filename": self.original_filename,
            "storage": self.storage_info.to_dict(),
            "duration_seconds": self.duration_seconds,
            "width": self.width,
            "height": self.height,
            "frame_rate": self.frame_rate,
            "video_codec": self.video_codec,
            "audio_codec": self.audio_codec,
            "bit_rate": self.bit_rate,
            "resolution": self.resolution_label,
            "created_at": self.created_at,
        }
