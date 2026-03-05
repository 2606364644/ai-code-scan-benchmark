

import threading
import logging
from typing import Optional, List, Dict

from app.models.storage_info import MediaFileInfo

logger = logging.getLogger(__name__)

class MediaFileNotFoundError(Exception):
    pass

class MediaRepository:
    

    def __init__(self):
        self._store: Dict[str, MediaFileInfo] = {}

        self._user_index: Dict[str, List[str]] = {}
        self._lock = threading.RLock()

    def save(self, info: MediaFileInfo) -> MediaFileInfo:
        
        with self._lock:
            self._store[info.file_id] = info
            self._user_index.setdefault(info.owner_user_id, [])
            if info.file_id not in self._user_index[info.owner_user_id]:
                self._user_index[info.owner_user_id].append(info.file_id)
            logger.debug("媒体元数据已保存: file_id=%s", info.file_id)
            return info

    def update(self, info: MediaFileInfo) -> MediaFileInfo:
        
        with self._lock:
            if info.file_id not in self._store:
                raise MediaFileNotFoundError(info.file_id)
            self._store[info.file_id] = info
            return info

    def find_by_id(self, file_id: str) -> Optional[MediaFileInfo]:
        
        with self._lock:
            return self._store.get(file_id)

    def find_by_storage_key(self, storage_key: str) -> Optional[MediaFileInfo]:
        
        with self._lock:
            for info in self._store.values():
                if info.storage_info.storage_key == storage_key:
                    return info
            return None

    def find_by_user(self, user_id: str, limit: int = 100) -> List[MediaFileInfo]:
        
        with self._lock:
            ids = self._user_index.get(user_id, [])
            results = [self._store[fid] for fid in ids if fid in self._store]
        results.sort(key=lambda f: f.created_at, reverse=True)
        return results[:limit]

    def delete(self, file_id: str) -> bool:
        
        with self._lock:
            info = self._store.pop(file_id, None)
            if info is None:
                return False
            user_files = self._user_index.get(info.owner_user_id, [])
            if file_id in user_files:
                user_files.remove(file_id)
            logger.info("媒体元数据已删除: file_id=%s", file_id)
            return True

    def count_by_user(self, user_id: str) -> int:
        
        with self._lock:
            return len(self._user_index.get(user_id, []))

    def get_storage_stats(self) -> Dict[str, int]:
        
        with self._lock:
            total_files = len(self._store)
            total_bytes = sum(
                f.storage_info.size_bytes for f in self._store.values()
            )
            return {
                "total_files": total_files,
                "total_bytes": total_bytes,
            }
