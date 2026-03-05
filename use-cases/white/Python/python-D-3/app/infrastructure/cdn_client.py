

import os
import logging
from typing import Optional, Dict, Any

logger = logging.getLogger(__name__)

DEFAULT_TIMEOUT = 30

ALLOWED_CONTENT_TYPES = {
    "image/jpeg",
    "image/png",
    "image/gif",
    "image/webp",
    "image/bmp",
}

class CdnClientError(Exception):
    

class BaseCdnClient:
    

    def put(
        self,
        bucket: str,
        key: str,
        data: bytes,
        content_type: str,
        metadata: Optional[Dict[str, str]] = None,
    ) -> str:
        
        raise NotImplementedError

    def delete(self, bucket: str, key: str) -> bool:
        
        raise NotImplementedError

    def exists(self, bucket: str, key: str) -> bool:
        
        raise NotImplementedError

class LocalCdnClient(BaseCdnClient):
    

    def __init__(self, base_dir: str = "/tmp/cdn_storage"):
        self._base_dir = base_dir
        os.makedirs(base_dir, exist_ok=True)

    def _safe_path(self, bucket: str, key: str) -> str:
        

        safe_key = os.path.normpath(key).lstrip("/\\")
        if ".." in safe_key:
            raise CdnClientError(f"非法的存储路径: {key}")
        bucket_dir = os.path.join(self._base_dir, bucket)
        os.makedirs(bucket_dir, exist_ok=True)
        return os.path.join(bucket_dir, safe_key)

    def put(
        self,
        bucket: str,
        key: str,
        data: bytes,
        content_type: str,
        metadata: Optional[Dict[str, str]] = None,
    ) -> str:
        if content_type not in ALLOWED_CONTENT_TYPES:
            raise CdnClientError(f"不允许的 Content-Type: {content_type}")

        path = self._safe_path(bucket, key)
        os.makedirs(os.path.dirname(path), exist_ok=True)

        with open(path, "wb") as f:
            f.write(data)

        logger.debug("本地存储写入: bucket=%s, key=%s, bytes=%d", bucket, key, len(data))
        return f"file://{path}"

    def delete(self, bucket: str, key: str) -> bool:
        path = self._safe_path(bucket, key)
        try:
            os.remove(path)
            return True
        except FileNotFoundError:
            return False

    def exists(self, bucket: str, key: str) -> bool:
        path = self._safe_path(bucket, key)
        return os.path.isfile(path)

class MockCdnClient(BaseCdnClient):
    

    def __init__(self):
        self._store: Dict[str, bytes] = {}
        self._metadata: Dict[str, Dict] = {}

    def put(
        self,
        bucket: str,
        key: str,
        data: bytes,
        content_type: str,
        metadata: Optional[Dict[str, str]] = None,
    ) -> str:
        if content_type not in ALLOWED_CONTENT_TYPES:
            raise CdnClientError(f"不允许的 Content-Type: {content_type}")
        store_key = f"{bucket}/{key}"
        self._store[store_key] = data
        self._metadata[store_key] = {"content_type": content_type, **(metadata or {})}
        return f"https://mock-cdn.example.com/{store_key}"

    def delete(self, bucket: str, key: str) -> bool:
        return self._store.pop(f"{bucket}/{key}", None) is not None

    def exists(self, bucket: str, key: str) -> bool:
        return f"{bucket}/{key}" in self._store

    def get(self, bucket: str, key: str) -> Optional[bytes]:
        return self._store.get(f"{bucket}/{key}")
