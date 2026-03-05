

import os
import logging
from typing import Optional, List

logger = logging.getLogger(__name__)

class LogStoreError(Exception):
    

class LocalLogStore:

    MAX_FILE_SIZE = 500 * 1024 * 1024

    def __init__(self, log_root: str):
        if not os.path.isabs(log_root):
            raise ValueError(f"log_root 必须为绝对路径: {log_root!r}")
        self._log_root = os.path.realpath(log_root)

    def file_exists(self, validated_path: str) -> bool:
        
        return os.path.isfile(validated_path)

    def get_file_size(self, validated_path: str) -> int:
        
        try:
            return os.path.getsize(validated_path)
        except OSError as e:
            raise LogStoreError(f"获取文件大小失败: {str(e)}")

    def read_lines(
        self,
        validated_path: str,
        start_line: int = 0,
        max_lines: int = 1000,
    ) -> List[str]:
        size = self.get_file_size(validated_path)
        if size > self.MAX_FILE_SIZE:
            raise LogStoreError("文件超过大小限制，拒绝读取")

        lines = []
        try:

            with open(validated_path, "r", encoding="utf-8", errors="replace") as f:
                current = 0
                for raw in f:
                    if current < start_line:
                        current += 1
                        continue
                    if len(lines) >= max_lines:
                        break
                    lines.append(raw.rstrip("\n"))
                    current += 1
        except (IOError, OSError) as e:
            raise LogStoreError(f"文件读取失败: {str(e)}")
        return lines

    def list_files(self, validated_service_dir: str) -> List[str]:
        try:
            entries = os.listdir(validated_service_dir)
        except OSError:
            return []
        return [e for e in entries if e.endswith((".log", ".gz", ".zip"))]

    @property
    def log_root(self) -> str:
        return self._log_root
