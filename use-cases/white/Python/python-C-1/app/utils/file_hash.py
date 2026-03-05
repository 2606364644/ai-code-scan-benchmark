

import os
import hashlib
import logging
from typing import Callable, Optional

logger = logging.getLogger(__name__)

SUPPORTED_ALGORITHMS = {"sha256", "sha1", "md5", "sha512"}

DEFAULT_CHUNK_SIZE = 8192

MAX_FILE_SIZE_BYTES = 500 * 1024 * 1024

class HashComputeError(Exception):
    
    pass

def compute_hash(
    file_path: str,
    algorithm: str = "sha256",
    progress_callback: Optional[Callable[[int, int], None]] = None,
    chunk_size: int = DEFAULT_CHUNK_SIZE,
) -> str:

    if algorithm not in SUPPORTED_ALGORITHMS:
        raise HashComputeError(
            f"不支持的哈希算法: {algorithm!r}，允许的算法: {sorted(SUPPORTED_ALGORITHMS)}"
        )

    if not os.path.isfile(file_path):
        raise HashComputeError(f"文件不存在: {file_path}")

    total_size = os.path.getsize(file_path)
    if total_size > MAX_FILE_SIZE_BYTES:
        raise HashComputeError(
            f"文件大小 {total_size} 字节超过单次计算限制 {MAX_FILE_SIZE_BYTES} 字节"
        )

    try:
        hasher = hashlib.new(algorithm)
    except ValueError as exc:
        raise HashComputeError(f"无法初始化哈希算法 {algorithm!r}: {exc}") from exc

    bytes_read = 0
    try:
        with open(file_path, "rb") as f:
            while True:
                chunk = f.read(chunk_size)
                if not chunk:
                    break
                hasher.update(chunk)
                bytes_read += len(chunk)

                if progress_callback is not None:
                    try:
                        progress_callback(bytes_read, total_size)
                    except Exception as cb_exc:

                        logger.warning("进度回调异常: %s", cb_exc)
    except OSError as exc:
        raise HashComputeError(f"读取文件失败: {exc}") from exc

    digest = hasher.hexdigest()
    logger.debug(
        "文件哈希计算完成: path=%s, algorithm=%s, digest=%s, size=%d",
        file_path,
        algorithm,
        digest,
        bytes_read,
    )
    return digest

def compute_hash_from_bytes(data: bytes, algorithm: str = "sha256") -> str:
    
    if algorithm not in SUPPORTED_ALGORITHMS:
        raise HashComputeError(f"不支持的哈希算法: {algorithm!r}")
    hasher = hashlib.new(algorithm)
    hasher.update(data)
    return hasher.hexdigest()

def verify_file_integrity(file_path: str, expected_hash: str, algorithm: str = "sha256") -> bool:
    try:
        actual_hash = compute_hash(file_path, algorithm)
        return actual_hash.lower() == expected_hash.lower()
    except HashComputeError as exc:
        logger.error("完整性校验失败: %s", exc)
        return False

def build_progress_logger(template_id: str) -> Callable[[int, int], None]:
    _last_pct = [0]

    def _callback(bytes_read: int, total_size: int) -> None:
        if total_size <= 0:
            return
        pct = int(bytes_read * 100 / total_size)

        if pct >= _last_pct[0] + 25:
            _last_pct[0] = pct
            logger.debug("哈希计算进度: template_id=%s, %d%%", template_id, pct)

    return _callback
