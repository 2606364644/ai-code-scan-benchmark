

import os
import logging
from typing import Dict, Optional

logger = logging.getLogger(__name__)

_LOCAL_BUCKET_DIR = os.environ.get("LOCAL_BUCKET_DIR", "/tmp/mock_bucket")

class ObjectStorageClient:
    

    def __init__(self, bucket: str = "default"):
        self._bucket = bucket
        os.makedirs(_LOCAL_BUCKET_DIR, exist_ok=True)

    def _resolve_key_path(self, key: str) -> str:
        safe_key = key.lstrip("/\\")
        abs_path = os.path.realpath(os.path.join(_LOCAL_BUCKET_DIR, safe_key))
        expected_prefix = os.path.realpath(_LOCAL_BUCKET_DIR)
        if not abs_path.startswith(expected_prefix + os.sep):
            raise ValueError(f"存储 key 路径越界: {key!r}")
        return abs_path

    def put_object(
        self,
        key: str,
        data: bytes,
        content_type: str = "application/octet-stream",
        metadata: Optional[Dict[str, str]] = None,
    ) -> None:
        
        abs_path = self._resolve_key_path(key)
        os.makedirs(os.path.dirname(abs_path), exist_ok=True)
        with open(abs_path, "wb") as f:
            f.write(data)
        logger.debug("对象存储 put: key=%s, size=%d", key, len(data))

    def get_object(self, key: str) -> bytes:
        
        abs_path = self._resolve_key_path(key)
        if not os.path.isfile(abs_path):
            raise FileNotFoundError(f"对象不存在: {key}")
        with open(abs_path, "rb") as f:
            return f.read()

    def delete_object(self, key: str) -> bool:
        
        try:
            abs_path = self._resolve_key_path(key)
            if os.path.isfile(abs_path):
                os.remove(abs_path)
                logger.debug("对象存储 delete: key=%s", key)
                return True
            return False
        except Exception as e:
            logger.error("删除对象失败: key=%s, error=%s", key, str(e))
            return False

    def object_exists(self, key: str) -> bool:
        
        try:
            abs_path = self._resolve_key_path(key)
            return os.path.isfile(abs_path)
        except ValueError:
            return False

    def get_object_size(self, key: str) -> int:
        
        abs_path = self._resolve_key_path(key)
        if not os.path.isfile(abs_path):
            raise FileNotFoundError(f"对象不存在: {key}")
        return os.path.getsize(abs_path)

    def copy_object(self, src_key: str, dst_key: str) -> None:
        
        import shutil
        src_path = self._resolve_key_path(src_key)
        dst_path = self._resolve_key_path(dst_key)
        os.makedirs(os.path.dirname(dst_path), exist_ok=True)
        shutil.copy2(src_path, dst_path)
        logger.debug("对象存储 copy: %s -> %s", src_key, dst_key)
