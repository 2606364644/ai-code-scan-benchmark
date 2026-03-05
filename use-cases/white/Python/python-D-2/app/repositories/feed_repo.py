

import threading
import logging
from typing import Optional, List, Dict

from app.models.feed_source import FeedSource, FEED_STATUS_ACTIVE, FEED_STATUS_PENDING
from app.models.feed_subscription import FeedSubscription

logger = logging.getLogger(__name__)

class FeedSourceRepository:
    

    _lock = threading.RLock()
    _store: Dict[str, FeedSource] = {}

    def save(self, source: FeedSource) -> None:
        with self._lock:
            self._store[source.source_id] = source
            logger.debug("FeedSource 已保存: id=%s", source.source_id)

    def update(self, source: FeedSource) -> None:
        with self._lock:
            if source.source_id not in self._store:
                raise KeyError(f"FeedSource 不存在: {source.source_id}")
            self._store[source.source_id] = source

    def find_by_id(self, source_id: str) -> Optional[FeedSource]:
        with self._lock:
            return self._store.get(source_id)

    def find_all(self) -> List[FeedSource]:
        with self._lock:
            return list(self._store.values())

    def find_all_active(self) -> List[FeedSource]:
        with self._lock:
            return [
                s for s in self._store.values()
                if s.status in (FEED_STATUS_ACTIVE, FEED_STATUS_PENDING)
            ]

    def find_all_fetchable(self) -> List[FeedSource]:
        with self._lock:
            return [s for s in self._store.values() if s.is_fetchable()]

    def delete(self, source_id: str) -> bool:
        with self._lock:
            if source_id in self._store:
                del self._store[source_id]
                return True
            return False

    def find_by_url(self, feed_url: str) -> Optional[FeedSource]:
        with self._lock:
            for s in self._store.values():
                if s.feed_url == feed_url:
                    return s
            return None

class SubscriptionRepository:
    

    _lock = threading.RLock()
    _store: Dict[str, FeedSubscription] = {}

    def save(self, sub: FeedSubscription) -> None:
        with self._lock:
            self._store[sub.sub_id] = sub

    def find_by_id(self, sub_id: str) -> Optional[FeedSubscription]:
        with self._lock:
            return self._store.get(sub_id)

    def find_by_user(self, user_id: str) -> List[FeedSubscription]:
        with self._lock:
            return [s for s in self._store.values() if s.user_id == user_id]

    def exists(self, user_id: str, feed_url: str) -> bool:
        with self._lock:
            return any(
                s.user_id == user_id and s.feed_url == feed_url
                for s in self._store.values()
            )

    def user_owns_source(self, user_id: str, source_id: str) -> bool:
        
        with self._lock:
            return any(
                s.user_id == user_id and s.feed_url == source_id
                for s in self._store.values()
            )

    def delete(self, sub_id: str) -> bool:
        with self._lock:
            if sub_id in self._store:
                del self._store[sub_id]
                return True
            return False

    def find_all_active(self) -> List[FeedSubscription]:
        with self._lock:
            return [s for s in self._store.values() if s.is_active()]

class FeedItemRepository:
    

    _lock = threading.RLock()
    _store: Dict[str, object] = {}
    _link_index: Dict[str, set] = {}

    def save(self, item) -> None:
        with self._lock:
            self._store[item.item_id] = item
            if item.source_id not in self._link_index:
                self._link_index[item.source_id] = set()
            self._link_index[item.source_id].add(item.link)

    def exists_by_link(self, source_id: str, link: str) -> bool:
        with self._lock:
            return link in self._link_index.get(source_id, set())

    def find_by_source(self, source_id: str) -> List:
        with self._lock:
            return [i for i in self._store.values() if i.source_id == source_id]
