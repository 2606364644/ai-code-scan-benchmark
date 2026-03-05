

import time
from dataclasses import dataclass, field
from typing import Optional, List, Dict, Any

ITEM_STATUS_UNREAD = "unread"
ITEM_STATUS_READ = "read"
ITEM_STATUS_STARRED = "starred"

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
    status: str = ITEM_STATUS_UNREAD
    language: Optional[str] = None
    thumbnail_url: Optional[str] = None
    extra: Dict[str, Any] = field(default_factory=dict)

    @property
    def is_read(self) -> bool:
        return self.status == ITEM_STATUS_READ

    def mark_read(self) -> None:
        self.status = ITEM_STATUS_READ

    def mark_unread(self) -> None:
        self.status = ITEM_STATUS_UNREAD

    def mark_starred(self) -> None:
        self.status = ITEM_STATUS_STARRED

    def to_dict(self) -> Dict[str, Any]:
        return {
            "item_id": self.item_id,
            "source_id": self.source_id,
            "title": self.title,
            "link": self.link,
            "summary": self.summary,
            "author": self.author,
            "published_at": self.published_at,
            "fetched_at": self.fetched_at,
            "tags": self.tags,
            "status": self.status,
            "language": self.language,
            "thumbnail_url": self.thumbnail_url,
        }

    @classmethod
    def from_dict(cls, data: Dict[str, Any]) -> "FeedItem":
        return cls(
            item_id=data["item_id"],
            source_id=data["source_id"],
            title=data.get("title", ""),
            link=data.get("link", ""),
            summary=data.get("summary"),
            content=data.get("content"),
            author=data.get("author"),
            published_at=data.get("published_at"),
            fetched_at=data.get("fetched_at", time.time()),
            tags=data.get("tags", []),
            status=data.get("status", ITEM_STATUS_UNREAD),
            language=data.get("language"),
            thumbnail_url=data.get("thumbnail_url"),
            extra=data.get("extra", {}),
        )

def deduplicate_items(existing_links: set, new_items: List[FeedItem]) -> List[FeedItem]:
    result = []
    seen = set(existing_links)
    for item in new_items:
        if item.link and item.link not in seen:
            seen.add(item.link)
            result.append(item)
    return result
