

import os
import shutil
import hashlib
import logging
from typing import Optional, BinaryIO

logger = logging.getLogger(__name__)

STORAGE_ROOT = os.environ.get("STORAGE_ROOT", "/tmp/report_storage")

class StorageError(OSError):
    pass

class LocalStorage:

    def __init__(self, root: Optional[str] = None):
        self._root = os.path.realpath(os.path.abspath(root or STORAGE_ROOT))
        os.makedirs(self._root, exist_ok=True)

    def _safe_path(self, key: str) -> str:
        

        clean_key = key.lstrip("/")
        candidate = os.path.realpath(os.path.join(self._root, clean_key))
        if not candidate.startswith(self._root + os.sep) and candidate != self._root:
            raise StorageError(f"存储 key 超出根目录: {key!r}")
        return candidate

    def put_object(self, key: str, data: bytes, content_type: str = "application/octet-stream") -> str:
        
        dest = self._safe_path(key)
        os.makedirs(os.path.dirname(dest), exist_ok=True)
        with open(dest, "wb") as f:
            f.write(data)
        logger.info("Storage.put_object: key=%s, size=%d", key, len(data))
        return key

    def get_object(self, key: str) -> bytes:
        
        src = self._safe_path(key)
        if not os.path.isfile(src):
            raise StorageError(f"对象不存在: {key!r}")
        with open(src, "rb") as f:
            return f.read()

    def copy_from_local(self, local_path: str, key: str) -> str:
        
        dest = self._safe_path(key)
        os.makedirs(os.path.dirname(dest), exist_ok=True)
        shutil.copy2(local_path, dest)
        logger.info("Storage.copy_from_local: %s -> %s", local_path, key)
        return key

    def delete_object(self, key: str) -> bool:
        
        path = self._safe_path(key)
        if os.path.isfile(path):
            os.remove(path)
            return True
        return False

    def object_exists(self, key: str) -> bool:
        
        path = self._safe_path(key)
        return os.path.isfile(path)

    def get_object_size(self, key: str) -> int:
        
        path = self._safe_path(key)
        if not os.path.isfile(path):
            raise StorageError(f"对象不存在: {key!r}")
        return os.path.getsize(path)

    def compute_md5(self, key: str) -> str:
        
        data = self.get_object(key)
        return hashlib.md5(data).hexdigest()
