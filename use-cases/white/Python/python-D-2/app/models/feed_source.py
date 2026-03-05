

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict

FEED_TYPE_RSS = "rss"
FEED_TYPE_ATOM = "atom"
FEED_TYPE_JSON_FEED = "json_feed"

FEED_STATUS_PENDING = "pending"
FEED_STATUS_ACTIVE = "active"
FEED_STATUS_ERROR = "error"
FEED_STATUS_DISABLED = "disabled"

ALLOWED_FEED_TYPES = {FEED_TYPE_RSS, FEED_TYPE_ATOM, FEED_TYPE_JSON_FEED}

MIN_FETCH_INTERVAL_MINUTES = 15
MAX_FETCH_INTERVAL_MINUTES = 1440

@dataclass
class FeedSource:
    
    source_id: str
    owner_id: str
    name: str
    feed_url: str
    feed_type: str = FEED_TYPE_RSS
    status: str = FEED_STATUS_PENDING
    fetch_interval_minutes: int = 60
    last_fetched_at: Optional[float] = None
    last_etag: Optional[str] = None
    last_modified: Optional[str] = None
    error_count: int = 0
    max_items: int = 100
    category_tags: List[str] = field(default_factory=list)
    created_at: float = field(default_factory=time.time)
    extra_config: Dict = field(default_factory=dict)

    def is_fetchable(self) -> bool:
        if self.status not in (FEED_STATUS_ACTIVE, FEED_STATUS_PENDING):
            return False
        if self.last_fetched_at is None:
            return True
        elapsed_minutes = (time.time() - self.last_fetched_at) / 60
        return elapsed_minutes >= self.fetch_interval_minutes

    def mark_fetch_success(self, etag: Optional[str] = None, last_modified: Optional[str] = None):
        self.last_fetched_at = time.time()
        self.error_count = 0
        self.status = FEED_STATUS_ACTIVE
        if etag:
            self.last_etag = etag
        if last_modified:
            self.last_modified = last_modified

    def mark_fetch_error(self, max_errors: int = 5):
        self.error_count += 1
        if self.error_count >= max_errors:
            self.status = FEED_STATUS_ERROR

@dataclass
class FeedItem:
    
    item_id: str
    source_id: str
    title: str
    link: str
    summary: Optional[str] = None
    content: Optional[str] = None
    author: Optional[str] = None
    published_at: Optional[float] = None
    fetched_at: float = field(default_factory=time.time)
    tags: List[str] = field(default_factory=list)
    is_read: bool = False
