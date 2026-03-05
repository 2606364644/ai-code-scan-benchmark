

import os
import uuid
import time
import shutil
import logging
from typing import Optional, List

logger = logging.getLogger(__name__)

TEMP_BASE_DIR = os.environ.get("UPLOAD_TEMP_DIR", "/tmp/uploads")

TEMP_FILE_MAX_AGE_SECONDS = 3600

class TempStore:
    

    def __init__(self, base_dir: str = TEMP_BASE_DIR):
        self._base_dir = os.path.realpath(base_dir)
        os.makedirs(self._base_dir, exist_ok=True)

    def _safe_temp_path(self, suffix: str = "tmp") -> str:
        safe_suffix = suffix.lower().lstrip(".")[:10]
        filename = f"{uuid.uuid4()}.{safe_suffix}"
        abs_path = os.path.realpath(os.path.join(self._base_dir, filename))
        if not abs_path.startswith(self._base_dir + os.sep):
            raise ValueError("临时路径生成异常")
        return abs_path

    def write_temp_file(self, data: bytes, suffix: str = "tmp") -> str:
        path = self._safe_temp_path(suffix)
        with open(path, "wb") as f:
            f.write(data)
        logger.debug("写入临时文件: path=%s, size=%d", path, len(data))
        return path

    def read_temp_file(self, path: str) -> bytes:
        real_path = os.path.realpath(path)
        if not real_path.startswith(self._base_dir + os.sep):
            raise PermissionError(f"路径不在临时目录内: {path!r}")
        if not os.path.isfile(real_path):
            raise FileNotFoundError(f"临时文件不存在: {path!r}")
        with open(real_path, "rb") as f:
            return f.read()

    def delete_temp_file(self, path: str) -> bool:
        
        try:
            real_path = os.path.realpath(path)
            if not real_path.startswith(self._base_dir + os.sep):
                logger.warning("尝试删除临时目录外的文件: %s", path)
                return False
            if os.path.isfile(real_path):
                os.remove(real_path)
                return True
            return False
        except Exception as e:
            logger.error("删除临时文件失败: path=%s, error=%s", path, str(e))
            return False

    def cleanup_expired(self) -> int:
        
        now = time.time()
        count = 0
        try:
            for filename in os.listdir(self._base_dir):
                file_path = os.path.join(self._base_dir, filename)
                if not os.path.isfile(file_path):
                    continue
                if now - os.path.getmtime(file_path) > TEMP_FILE_MAX_AGE_SECONDS:
                    os.remove(file_path)
                    count += 1
        except Exception as e:
            logger.error("清理临时文件失败: %s", str(e))
        logger.info("清理过期临时文件: %d 个", count)
        return count

    def get_temp_dir_usage_bytes(self) -> int:
        
        total = 0
        for filename in os.listdir(self._base_dir):
            fp = os.path.join(self._base_dir, filename)
            if os.path.isfile(fp):
                total += os.path.getsize(fp)
        return total
