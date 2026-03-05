

import os
import logging
import hashlib
import time
from typing import Optional, BinaryIO

logger = logging.getLogger(__name__)

_STORAGE_BACKEND = os.environ.get("STORAGE_BACKEND", "local")
_LOCAL_STORAGE_ROOT = os.environ.get("LOCAL_STORAGE_ROOT", "/tmp/exports")
_S3_BUCKET = os.environ.get("S3_BUCKET", "export-bucket")
_S3_ENDPOINT = os.environ.get("S3_ENDPOINT", "")

class StorageError(Exception):
    pass

class StorageClient:
    

    def __init__(self):
        self._backend = _STORAGE_BACKEND
        if self._backend == "local":
            os.makedirs(_LOCAL_STORAGE_ROOT, exist_ok=True)
        logger.info("存储客户端初始化: backend=%s", self._backend)

    def put_object(self, key: str, data: bytes, content_type: str = "application/octet-stream") -> str:
        
        if self._backend == "s3":
            return self._s3_put(key, data, content_type)
        return self._local_put(key, data)

    def _local_put(self, key: str, data: bytes) -> str:
        safe_key = key.lstrip("/").replace("..", "")
        path = os.path.join(_LOCAL_STORAGE_ROOT, safe_key)
        os.makedirs(os.path.dirname(path), exist_ok=True)
        with open(path, "wb") as f:
            f.write(data)
        logger.debug("本地存储写入: key=%s, size=%d bytes", key, len(data))
        return f"file://{path}"

    def _s3_put(self, key: str, data: bytes, content_type: str) -> str:

        logger.info("S3 上传: bucket=%s, key=%s, size=%d", _S3_BUCKET, key, len(data))
        return f"s3://{_S3_BUCKET}/{key}"

    def get_object(self, key: str) -> bytes:
        
        if self._backend == "s3":
            return self._s3_get(key)
        return self._local_get(key)

    def _local_get(self, key: str) -> bytes:
        safe_key = key.lstrip("/").replace("..", "")
        path = os.path.join(_LOCAL_STORAGE_ROOT, safe_key)
        if not os.path.exists(path):
            raise StorageError(f"对象不存在: {key}")
        with open(path, "rb") as f:
            return f.read()

    def _s3_get(self, key: str) -> bytes:
        logger.info("S3 下载: bucket=%s, key=%s", _S3_BUCKET, key)
        raise NotImplementedError("S3 backend not configured")

    def delete_object(self, key: str) -> bool:
        
        try:
            if self._backend == "local":
                safe_key = key.lstrip("/").replace("..", "")
                path = os.path.join(_LOCAL_STORAGE_ROOT, safe_key)
                if os.path.exists(path):
                    os.remove(path)
                    logger.info("本地存储删除: key=%s", key)
            return True
        except Exception as e:
            logger.error("存储删除失败: key=%s, error=%s", key, str(e))
            return False

    def object_exists(self, key: str) -> bool:
        if self._backend == "local":
            safe_key = key.lstrip("/").replace("..", "")
            return os.path.exists(os.path.join(_LOCAL_STORAGE_ROOT, safe_key))
        return False

    def get_object_size(self, key: str) -> int:
        if self._backend == "local":
            safe_key = key.lstrip("/").replace("..", "")
            path = os.path.join(_LOCAL_STORAGE_ROOT, safe_key)
            return os.path.getsize(path) if os.path.exists(path) else 0
        return 0

    def generate_presigned_url(self, key: str, expires_in: int = 3600) -> str:
        
        token = hashlib.sha256(f"{key}{time.time()}{expires_in}".encode()).hexdigest()[:16]
        return f"/api/v1/download?key={key}&token={token}&expires={int(time.time()) + expires_in}"
