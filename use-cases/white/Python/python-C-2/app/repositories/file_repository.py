

import logging
from typing import Optional, List, Dict

from app.models.user_file import UserFileRecord, UPLOAD_STATUS_COMPLETE

logger = logging.getLogger(__name__)

_store: Dict[str, UserFileRecord] = {}

class FileRepository:
    

    def save(self, record: UserFileRecord) -> None:
        _store[record.file_id] = record
        logger.debug("保存文件记录: file_id=%s", record.file_id)

    def find_by_id(self, file_id: str) -> Optional[UserFileRecord]:
        if not file_id or not isinstance(file_id, str):
            return None
        return _store.get(file_id)

    def find_by_owner(
        self,
        owner_id: str,
        limit: int = 50,
        offset: int = 0,
        folder_id: Optional[str] = None,
    ) -> List[UserFileRecord]:
        results = [
            r for r in _store.values()
            if r.owner_id == owner_id
            and r.deleted_at is None
            and r.status == UPLOAD_STATUS_COMPLETE
            and (folder_id is None or r.parent_folder_id == folder_id)
        ]
        results.sort(key=lambda r: r.created_at, reverse=True)
        return results[offset: offset + limit]

    def find_by_storage_key(self, storage_key: str) -> Optional[UserFileRecord]:
        
        for record in _store.values():
            if record.storage_key == storage_key:
                return record
        return None

    def find_by_ids(self, file_ids: List[str]) -> List[UserFileRecord]:
        
        result = []
        for fid in file_ids:
            if not isinstance(fid, str) or not fid:
                continue
            record = _store.get(fid)
            if record and record.deleted_at is None:
                result.append(record)
        return result

    def count_by_owner(self, owner_id: str) -> int:
        return sum(
            1 for r in _store.values()
            if r.owner_id == owner_id and r.deleted_at is None
        )

    def soft_delete(self, file_id: str) -> bool:
        record = _store.get(file_id)
        if not record:
            return False
        record.soft_delete()
        return True

    def list_all_paginated(
        self,
        limit: int = 100,
        offset: int = 0,
        include_deleted: bool = False,
    ) -> List[UserFileRecord]:
        
        results = [
            r for r in _store.values()
            if include_deleted or r.deleted_at is None
        ]
        results.sort(key=lambda r: r.created_at, reverse=True)
        return results[offset: offset + limit]

    def total_count(self, include_deleted: bool = False) -> int:
        return sum(
            1 for r in _store.values()
            if include_deleted or r.deleted_at is None
        )
