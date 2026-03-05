

import json
import uuid
import time
import logging
from typing import List, Tuple, Optional

import feedparser

from app.models.feed_item import FeedItem

logger = logging.getLogger(__name__)

_ALLOWED_FEED_TYPES = {"rss", "atom", "json_feed"}

MAX_PARSE_ITEMS = 500

def _parse_rss_content(content: bytes, source_id: str, max_items: int) -> List[FeedItem]:
    
    parsed = feedparser.parse(content)
    items = []
    for entry in parsed.entries[:max_items]:
        pub = None
        if entry.get("published_parsed"):
            try:
                pub = time.mktime(entry.published_parsed)
            except (OverflowError, OSError):
                pub = None
        items.append(FeedItem(
            item_id=str(uuid.uuid4()),
            source_id=source_id,
            title=entry.get("title", "")[:512],
            link=entry.get("link", ""),
            summary=entry.get("summary", "")[:2048] if entry.get("summary") else None,
            content=(entry.get("content") or [{}])[0].get("value"),
            author=entry.get("author", "")[:128] if entry.get("author") else None,
            published_at=pub,
            tags=[t.get("term", "") for t in entry.get("tags", [])],
        ))
    return items

def _parse_atom_content(content: bytes, source_id: str, max_items: int) -> List[FeedItem]:
    
    return _parse_rss_content(content, source_id, max_items)

def _parse_json_feed_content(content: bytes, source_id: str, max_items: int) -> List[FeedItem]:
    
    try:
        data = json.loads(content.decode("utf-8", errors="replace"))
    except json.JSONDecodeError as e:
        raise ValueError(f"JSON Feed 解析失败: {e}") from e

    items = []
    for entry in data.get("items", [])[:max_items]:
        author = entry.get("author", {})
        author_name = author.get("name") if isinstance(author, dict) else str(author)
        items.append(FeedItem(
            item_id=str(uuid.uuid4()),
            source_id=source_id,
            title=entry.get("title", "")[:512],
            link=entry.get("url") or entry.get("external_url", ""),
            summary=entry.get("summary", "")[:2048] if entry.get("summary") else None,
            content=entry.get("content_html") or entry.get("content_text"),
            author=(author_name or "")[:128] or None,
            tags=entry.get("tags", [])[:20],
        ))
    return items

FEED_PARSERS = {
    "rss": _parse_rss_content,
    "atom": _parse_atom_content,
    "json_feed": _parse_json_feed_content,
}

def detect_feed_type(content: bytes) -> str:
    if not content:
        return "rss"
    head = content[:512].lower()
    if b'"version": "https://jsonfeed.org' in head or b'"items"' in head and b'"version"' in head:
        return "json_feed"
    if b"<feed" in head and b"xmlns" in head:
        return "atom"
    return "rss"

class FeedParserService:
    

    def parse(
        self,
        content: bytes,
        source_id: str,
        max_items: int = 100,
        hint_type: Optional[str] = None,
    ) -> Tuple[List[FeedItem], str]:
        if not content:
            return [], "unknown"

        max_items = min(max_items, MAX_PARSE_ITEMS)

        detected_type = detect_feed_type(content)
        if hint_type and hint_type in _ALLOWED_FEED_TYPES:
            feed_type = hint_type
        else:
            feed_type = detected_type

        if feed_type not in _ALLOWED_FEED_TYPES:
            feed_type = "rss"

        parse_fn = FEED_PARSERS[feed_type]
        try:
            items = parse_fn(content, source_id, max_items)
        except Exception as e:
            logger.error("Feed 解析异常: type=%s, error=%s", feed_type, str(e))
            raise ValueError(f"解析失败 [{feed_type}]: {e}") from e

        logger.info("Feed 解析完成: type=%s, items=%d", feed_type, len(items))
        return items, feed_type
