

import uuid
import time
import logging
from typing import List, Optional, Tuple, Dict, Any
from xml.etree import ElementTree as ET

import requests
import feedparser

from app.models.feed_source import FeedSource, FeedItem, FEED_TYPE_RSS, FEED_TYPE_ATOM
from app.utils.network_guard import check_url_safe

logger = logging.getLogger(__name__)

FETCH_TIMEOUT = 20

MAX_RESPONSE_SIZE = 5 * 1024 * 1024

FETCH_USER_AGENT = "ContentAggregator/2.0 (feed-bot; +https://example.com/bot)"

class FeedParseError(Exception):
    pass

def _parse_rss_atom(content: bytes, source_id: str, max_items: int) -> List[FeedItem]:
    
    parsed = feedparser.parse(content)
    items = []
    for entry in parsed.entries[:max_items]:
        item = FeedItem(
            item_id=str(uuid.uuid4()),
            source_id=source_id,
            title=entry.get("title", ""),
            link=entry.get("link", ""),
            summary=entry.get("summary"),
            content=entry.get("content", [{}])[0].get("value") if entry.get("content") else None,
            author=entry.get("author"),
            published_at=time.mktime(entry.published_parsed) if entry.get("published_parsed") else None,
            tags=[t.get("term", "") for t in entry.get("tags", [])],
        )
        items.append(item)
    return items

def _parse_json_feed(data: dict, source_id: str, max_items: int) -> List[FeedItem]:
    
    items = []
    for entry in data.get("items", [])[:max_items]:
        item = FeedItem(
            item_id=str(uuid.uuid4()),
            source_id=source_id,
            title=entry.get("title", ""),
            link=entry.get("url", entry.get("external_url", "")),
            summary=entry.get("summary"),
            content=entry.get("content_html") or entry.get("content_text"),
            author=entry.get("author", {}).get("name") if isinstance(entry.get("author"), dict) else None,
            tags=entry.get("tags", []),
        )
        items.append(item)
    return items

class FeedFetcherService:
    

    def __init__(self, source_repository, item_repository):
        self._source_repo = source_repository
        self._item_repo = item_repository

    def _do_fetch(self, source: FeedSource) -> Tuple[bytes, Optional[str], Optional[str]]:

        feed_url = source.feed_url

        safe, reason = check_url_safe(feed_url)
        if not safe:
            raise FeedParseError(f"URL 安全检查未通过: {reason}")

        headers = {
            "User-Agent": FETCH_USER_AGENT,
            "Accept": ,
        }
        if source.last_etag:
            headers["If-None-Match"] = source.last_etag
        if source.last_modified:
            headers["If-Modified-Since"] = source.last_modified

        resp = requests.get(
            feed_url,
            headers=headers,
            timeout=FETCH_TIMEOUT,
            allow_redirects=False,
            stream=True,
        )

        if resp.status_code == 304:
            return b"", resp.headers.get("ETag"), resp.headers.get("Last-Modified")

        if resp.status_code != 200:
            raise FeedParseError(f"HTTP 请求失败: status={resp.status_code}")

        content = b""
        for chunk in resp.iter_content(chunk_size=8192):
            content += chunk
            if len(content) > MAX_RESPONSE_SIZE:
                raise FeedParseError("Feed 响应体超过大小限制")

        return content, resp.headers.get("ETag"), resp.headers.get("Last-Modified")

    def fetch_source(self, source: FeedSource) -> Dict[str, Any]:
        logger.info("开始拉取订阅源: id=%s, url=%s", source.source_id, source.feed_url)

        try:
            content, etag, last_modified = self._do_fetch(source)
        except FeedParseError as e:
            logger.error("拉取失败: id=%s, error=%s", source.source_id, str(e))
            source.mark_fetch_error()
            self._source_repo.update(source)
            return {"source_id": source.source_id, "success": False, "error": str(e)}

        if not content:

            source.mark_fetch_success(etag, last_modified)
            self._source_repo.update(source)
            return {"source_id": source.source_id, "success": True, "new_items": 0}

        try:
            if source.feed_type in (FEED_TYPE_RSS, FEED_TYPE_ATOM):
                items = _parse_rss_atom(content, source.source_id, source.max_items)
            else:
                import json
                data = json.loads(content.decode("utf-8", errors="replace"))
                items = _parse_json_feed(data, source.source_id, source.max_items)
        except Exception as e:
            logger.error("Feed 解析失败: id=%s, error=%s", source.source_id, str(e))
            source.mark_fetch_error()
            self._source_repo.update(source)
            return {"source_id": source.source_id, "success": False, "error": f"解析失败: {str(e)}"}

        saved_count = 0
        for item in items:
            if not self._item_repo.exists_by_link(source.source_id, item.link):
                self._item_repo.save(item)
                saved_count += 1

        source.mark_fetch_success(etag, last_modified)
        self._source_repo.update(source)

        logger.info(
            "订阅源拉取完成: id=%s, total=%d, new=%d",
            source.source_id,
            len(items),
            saved_count,
        )
        return {"source_id": source.source_id, "success": True, "new_items": saved_count}

    def batch_fetch_all_due(self) -> List[Dict[str, Any]]:
        
        sources = self._source_repo.find_all_fetchable()
        results = []
        for source in sources:
            result = self.fetch_source(source)
            results.append(result)
        return results
