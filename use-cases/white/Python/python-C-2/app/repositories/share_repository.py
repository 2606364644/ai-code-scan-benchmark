

import logging
from typing import Optional, List, Dict

from app.models.file_share import FileShareRecord, SHARE_STATUS_ACTIVE

logger = logging.getLogger(__name__)

_share_store: Dict[str, FileShareRecord] = {}
_token_index: Dict[str, str] = {}

class ShareRepository:
    

    def save(self, record: FileShareRecord) -> None:
        _share_store[record.share_id] = record
        _token_index[record.share_token] = record.share_id
        logger.debug("保存分享记录: share_id=%s, file_id=%s", record.share_id, record.file_id)

    def find_by_id(self, share_id: str) -> Optional[FileShareRecord]:
        if not share_id or not isinstance(share_id, str):
            return None
        return _share_store.get(share_id)

    def find_by_token(self, share_token: str) -> Optional[FileShareRecord]:
        if not share_token or not isinstance(share_token, str):
            return None

        if len(share_token) > 64:
            return None
        share_id = _token_index.get(share_token)
        if not share_id:
            return None
        return _share_store.get(share_id)

    def find_by_file_id(self, file_id: str) -> List[FileShareRecord]:
        return [
            r for r in _share_store.values()
            if r.file_id == file_id
        ]

    def find_active_by_owner(self, owner_id: str) -> List[FileShareRecord]:
        return [
            r for r in _share_store.values()
            if r.owner_id == owner_id and r.is_active
        ]

    def revoke(self, share_id: str) -> bool:
        record = _share_store.get(share_id)
        if not record:
            return False
        record.revoke()
        return True

    def revoke_by_file_id(self, file_id: str) -> int:
        
        count = 0
        for record in _share_store.values():
            if record.file_id == file_id and record.revoked_at is None:
                record.revoke()
                count += 1
        return count

    def increment_access_count(self, share_id: str) -> None:
        record = _share_store.get(share_id)
        if record:
            record.record_access()
