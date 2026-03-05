

import os
import logging
from typing import Dict, List, Optional, Tuple

logger = logging.getLogger(__name__)

MAX_INDEXED_FILE_SIZE = 200 * 1024 * 1024

class SearchIndex:

    def __init__(self):

        self._index: Dict[str, List[Tuple[int, int]]] = {}
        self._indexed_paths: Dict[str, str] = {}

    def _make_key(self, service_name: str, log_date: str) -> str:
        return f"{service_name}/{log_date}"

    def is_indexed(self, service_name: str, log_date: str) -> bool:
        key = self._make_key(service_name, log_date)
        return key in self._index

    def build_index(
        self,
        service_name: str,
        log_date: str,
        validated_path: str,
    ) -> bool:
        if not os.path.isfile(validated_path):
            logger.warning("索引目标文件不存在: %s", validated_path)
            return False

        size = os.path.getsize(validated_path)
        if size > MAX_INDEXED_FILE_SIZE:
            logger.info("文件过大，跳过索引: %s (%d bytes)", validated_path, size)
            return False

        key = self._make_key(service_name, log_date)
        offsets: List[Tuple[int, int]] = []

        try:
            with open(validated_path, "rb") as f:
                line_no = 0
                offset = 0
                for raw in f:
                    offsets.append((line_no, offset))
                    offset += len(raw)
                    line_no += 1
        except OSError as e:
            logger.error("建立索引失败: %s -> %s", validated_path, str(e))
            return False

        self._index[key] = offsets
        self._indexed_paths[key] = validated_path
        logger.debug("索引建立完成: key=%s, lines=%d", key, len(offsets))
        return True

    def get_line_count(self, service_name: str, log_date: str) -> int:
        
        key = self._make_key(service_name, log_date)
        offsets = self._index.get(key)
        return len(offsets) if offsets else -1

    def invalidate(self, service_name: str, log_date: str) -> None:
        
        key = self._make_key(service_name, log_date)
        self._index.pop(key, None)
        self._indexed_paths.pop(key, None)
