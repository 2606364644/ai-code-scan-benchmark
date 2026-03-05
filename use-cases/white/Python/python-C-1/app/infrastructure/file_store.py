

import os
import logging
from typing import Optional, BinaryIO, List
from dataclasses import dataclass

from app.utils.path_guard import assert_within_root
from app.utils.file_hash import compute_hash, verify_file_integrity

logger = logging.getLogger(__name__)

STORAGE_ROOT = os.environ.get("STORAGE_ROOT", "/data/file_store")

TEMP_DIR_NAME = "_tmp"

MAX_WRITE_SIZE = 100 * 1024 * 1024

@dataclass
class FileMetadata:
    
    relative_path: str
    size: int
    hash_sha256: str
    content_type: str = "application/octet-stream"

class FileStoreError(Exception):
    pass

class FileStore:
    

    def __init__(self, root: str = STORAGE_ROOT):

        self._root = os.path.realpath(os.path.abspath(root))

    def _safe_full_path(self, relative_path: str) -> str:

        stripped = relative_path.lstrip("/\\")
        full_path = os.path.realpath(os.path.join(self._root, stripped))

        safe, err = assert_within_root(full_path, self._root)
        if not safe:
            raise FileStoreError(f"路径越界: {relative_path!r} -> {err}")

        return full_path

    def read(self, relative_path: str) -> bytes:
        
        full_path = self._safe_full_path(relative_path)
        if not os.path.isfile(full_path):
            raise FileStoreError(f"文件不存在: {relative_path!r}")
        with open(full_path, "rb") as f:
            return f.read()

    def write(self, relative_path: str, data: bytes, overwrite: bool = False) -> FileMetadata:
        
        if len(data) > MAX_WRITE_SIZE:
            raise FileStoreError(f"写入数据超过大小限制: {len(data)} 字节")

        full_path = self._safe_full_path(relative_path)

        if not overwrite and os.path.exists(full_path):
            raise FileStoreError(f"文件已存在: {relative_path!r}，如需覆盖请设置 overwrite=True")

        parent_dir = os.path.dirname(full_path)
        safe, err = assert_within_root(parent_dir, self._root)
        if not safe:
            raise FileStoreError(f"目标目录越界: {err}")

        os.makedirs(parent_dir, exist_ok=True)

        with open(full_path, "wb") as f:
            f.write(data)

        file_hash = compute_hash(full_path)
        size = os.path.getsize(full_path)
        logger.info("文件已写入: relative=%s, size=%d, hash=%s", relative_path, size, file_hash)

        return FileMetadata(
            relative_path=relative_path,
            size=size,
            hash_sha256=file_hash,
        )

    def delete(self, relative_path: str) -> bool:
        
        full_path = self._safe_full_path(relative_path)
        if not os.path.isfile(full_path):
            return False
        os.remove(full_path)
        logger.info("文件已删除: relative=%s", relative_path)
        return True

    def exists(self, relative_path: str) -> bool:
        
        try:
            full_path = self._safe_full_path(relative_path)
        except FileStoreError:
            return False
        return os.path.isfile(full_path)

    def list_files(self, subdir: str = "") -> List[str]:
        
        if subdir:
            base = self._safe_full_path(subdir)
        else:
            base = self._root

        if not os.path.isdir(base):
            return []

        result = []
        for entry in os.scandir(base):
            if entry.is_file(follow_symlinks=False):
                rel = os.path.relpath(entry.path, self._root)
                result.append(rel)
        return sorted(result)

    def verify_integrity(self, relative_path: str, expected_hash: str) -> bool:
        
        try:
            full_path = self._safe_full_path(relative_path)
        except FileStoreError as exc:
            logger.warning("完整性校验路径错误: %s", exc)
            return False
        return verify_file_integrity(full_path, expected_hash)

    def get_size(self, relative_path: str) -> int:
        
        full_path = self._safe_full_path(relative_path)
        if not os.path.isfile(full_path):
            raise FileStoreError(f"文件不存在: {relative_path!r}")
        return os.path.getsize(full_path)
