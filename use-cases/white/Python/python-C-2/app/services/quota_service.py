

import logging
from typing import Dict, Any, Optional

from app.models.file_quota import (
    UserQuotaRecord,
    DEFAULT_FILE_COUNT_LIMIT,
    DEFAULT_STORAGE_BYTES_LIMIT,
    MAX_STORAGE_BYTES_CEILING,
    MAX_FILE_COUNT_CEILING,
)

logger = logging.getLogger(__name__)

_quota_store: Dict[str, UserQuotaRecord] = {}

class QuotaService:
    

    def _get_or_create(self, user_id: str) -> UserQuotaRecord:
        if user_id not in _quota_store:
            _quota_store[user_id] = UserQuotaRecord(user_id=user_id)
        return _quota_store[user_id]

    def get_usage(self, user_id: str) -> Dict[str, Any]:
        record = self._get_or_create(user_id)
        return {
            "file_count": record.used_file_count,
            "total_bytes": record.used_bytes,
        }

    def get_limit_bytes(self, user_id: str) -> int:
        record = self._get_or_create(user_id)
        return record.storage_bytes_limit

    def get_quota_info(self, user_id: str) -> Dict[str, Any]:
        record = self._get_or_create(user_id)
        return record.to_dict()

    def check_can_upload(self, user_id: str, file_size: int) -> bool:
        record = self._get_or_create(user_id)
        return record.can_upload(file_size)

    def increment(self, user_id: str, file_size: int) -> None:
        
        record = self._get_or_create(user_id)
        record.add_usage(file_size)
        logger.debug(
            "配额更新: user=%s, used_bytes=%d, used_count=%d",
            user_id, record.used_bytes, record.used_file_count,
        )

    def decrement(self, user_id: str, file_size: int) -> None:
        
        record = self._get_or_create(user_id)
        record.remove_usage(file_size)
        logger.debug(
            "配额释放: user=%s, used_bytes=%d, used_count=%d",
            user_id, record.used_bytes, record.used_file_count,
        )

    def set_quota(
        self,
        user_id: str,
        bytes_limit: Optional[int] = None,
        file_count_limit: Optional[int] = None,
    ) -> Dict[str, Any]:
        record = self._get_or_create(user_id)

        if bytes_limit is not None:
            if not isinstance(bytes_limit, int) or bytes_limit < 0:
                return {"success": False, "error": }
            if bytes_limit > MAX_STORAGE_BYTES_CEILING:
                return {"success": False, "error": f"超出最大允许配额 {MAX_STORAGE_BYTES_CEILING}"}
            record.storage_bytes_limit = bytes_limit

        if file_count_limit is not None:
            if not isinstance(file_count_limit, int) or file_count_limit < 0:
                return {"success": False, "error": }
            if file_count_limit > MAX_FILE_COUNT_CEILING:
                return {"success": False, "error": f"超出最大允许文件数 {MAX_FILE_COUNT_CEILING}"}
            record.file_count_limit = file_count_limit

        logger.info(
            "配额调整: user=%s, bytes_limit=%s, file_count_limit=%s",
            user_id, bytes_limit, file_count_limit,
        )
        return {"success": True, "quota": record.to_dict()}

    def reset_usage(self, user_id: str) -> None:
        
        record = self._get_or_create(user_id)
        import time
        record.used_bytes = 0
        record.used_file_count = 0
        record.last_reset_at = time.time()
        logger.warning("配额用量已重置: user=%s", user_id)
