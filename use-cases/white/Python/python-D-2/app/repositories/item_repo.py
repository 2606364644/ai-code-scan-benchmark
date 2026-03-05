

import threading
import logging
from typing import Optional, List, Tuple, Dict

from app.models.feed_item import FeedItem, ITEM_STATUS_READ, ITEM_STATUS_UNREAD

logger = logging.getLogger(__name__)

class FeedItemRepository:
    

    _lock = threading.RLock()
    _store: Dict[str, FeedItem] = {}

    _link_index: Dict[str, set] = {}

    def save(self, item: FeedItem) -> None:
        with self._lock:
            self._store[item.item_id] = item
            self._link_index.setdefault(item.source_id, set()).add(item.link)
            logger.debug("条目已保存: item_id=%s, source=%s", item.item_id, item.source_id)

    def save_batch(self, items: List[FeedItem]) -> int:
        
        saved = 0
        with self._lock:
            for item in items:
                if item.link not in self._link_index.get(item.source_id, set()):
                    self._store[item.item_id] = item
                    self._link_index.setdefault(item.source_id, set()).add(item.link)
                    saved += 1
        return saved

    def find_by_id(self, item_id: str) -> Optional[FeedItem]:
        with self._lock:
            return self._store.get(item_id)

    def find_by_source(self, source_id: str, limit: int = 100) -> List[FeedItem]:
        with self._lock:
            items = [i for i in self._store.values() if i.source_id == source_id]
            items.sort(key=lambda x: x.fetched_at or 0, reverse=True)
            return items[:limit]

    def find_by_sources(
        self,
        source_ids: List[str],
        page: int = 1,
        page_size: int = 20,
        only_unread: bool = False,
    ) -> Tuple[List[FeedItem], int]:
        with self._lock:
            source_set = set(source_ids)
            items = [
                i for i in self._store.values()
                if i.source_id in source_set
            ]
            if only_unread:
                items = [i for i in items if i.status == ITEM_STATUS_UNREAD]

            items.sort(key=lambda x: x.fetched_at or 0, reverse=True)
            total = len(items)
            start = (page - 1) * page_size
            end = start + page_size
            return items[start:end], total

    def exists_by_link(self, source_id: str, link: str) -> bool:
        with self._lock:
            return link in self._link_index.get(source_id, set())

    def mark_as_read(self, item_id: str) -> bool:
        with self._lock:
            item = self._store.get(item_id)
            if item:
                item.mark_read()
                return True
            return False

    def mark_as_unread(self, item_id: str) -> bool:
        with self._lock:
            item = self._store.get(item_id)
            if item:
                item.mark_unread()
                return True
            return False

    def count_unread(self, source_ids: List[str]) -> int:
        with self._lock:
            source_set = set(source_ids)
            return sum(
                1 for i in self._store.values()
                if i.source_id in source_set and i.status == ITEM_STATUS_UNREAD
            )

    def delete_by_source(self, source_id: str) -> int:
        
        with self._lock:
            to_delete = [
                item_id for item_id, item in self._store.items()
                if item.source_id == source_id
            ]
            for item_id in to_delete:
                del self._store[item_id]
            if source_id in self._link_index:
                del self._link_index[source_id]
            return len(to_delete)
