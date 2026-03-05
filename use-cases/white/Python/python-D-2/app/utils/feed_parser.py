

import json
import uuid
import time
import logging
from typing import List, Optional
from xml.etree import ElementTree as ET

logger = logging.getLogger(__name__)

ALLOWED_FORMATS = {"rss2", "atom", "json_feed", "rdf"}

_MAX_ITEMS = 500
_MAX_TITLE_LEN = 512
_MAX_SUMMARY_LEN = 4096

def parse_rss2_content(content: bytes) -> List[dict]:
    
    try:
        root = ET.fromstring(content)
    except ET.ParseError as e:
        raise ValueError(f"RSS2 XML 解析失败: {e}") from e

    ns = {}
    channel = root.find("channel")
    if channel is None:
        return []

    items = []
    for item_el in channel.findall("item")[:_MAX_ITEMS]:
        title = (item_el.findtext("title") or "")[:_MAX_TITLE_LEN]
        link = item_el.findtext("link") or ""
        description = (item_el.findtext("description") or "")[:_MAX_SUMMARY_LEN]
        pub_date = item_el.findtext("pubDate") or ""
        guid = item_el.findtext("guid") or link or str(uuid.uuid4())

        items.append({
            "item_id": str(uuid.uuid4()),
            "title": title,
            "link": link,
            "summary": description or None,
            "published_raw": pub_date,
            "guid": guid,
            "fetched_at": time.time(),
        })
    return items

def parse_atom_content(content: bytes) -> List[dict]:
    
    _ATOM_NS = "http://www.w3.org/2005/Atom"
    try:
        root = ET.fromstring(content)
    except ET.ParseError as e:
        raise ValueError(f"Atom XML 解析失败: {e}") from e

    items = []
    for entry in root.findall(f"{{{_ATOM_NS}}}entry")[:_MAX_ITEMS]:
        title_el = entry.find(f"{{{_ATOM_NS}}}title")
        title = (title_el.text or "")[:_MAX_TITLE_LEN] if title_el is not None else ""

        link_el = entry.find(f"{{{_ATOM_NS}}}link")
        link = link_el.get("href", "") if link_el is not None else ""

        summary_el = entry.find(f"{{{_ATOM_NS}}}summary")
        summary = (summary_el.text or "")[:_MAX_SUMMARY_LEN] if summary_el is not None else None

        published_el = entry.find(f"{{{_ATOM_NS}}}published")
        published_raw = published_el.text if published_el is not None else ""

        items.append({
            "item_id": str(uuid.uuid4()),
            "title": title,
            "link": link,
            "summary": summary,
            "published_raw": published_raw,
            "fetched_at": time.time(),
        })
    return items

def parse_json_feed_content(content: bytes) -> List[dict]:
    
    try:
        data = json.loads(content.decode("utf-8", errors="replace"))
    except json.JSONDecodeError as e:
        raise ValueError(f"JSON Feed 解析失败: {e}") from e

    items = []
    for entry in data.get("items", [])[:_MAX_ITEMS]:
        author = entry.get("author") or {}
        author_name = author.get("name") if isinstance(author, dict) else str(author)
        items.append({
            "item_id": str(uuid.uuid4()),
            "title": (entry.get("title") or "")[:_MAX_TITLE_LEN],
            "link": entry.get("url") or entry.get("external_url", ""),
            "summary": (entry.get("summary") or "")[:_MAX_SUMMARY_LEN] or None,
            "author": (author_name or "")[:128] or None,
            "tags": (entry.get("tags") or [])[:20],
            "fetched_at": time.time(),
        })
    return items

def parse_rdf_content(content: bytes) -> List[dict]:
    
    _RDF_NS = "http://www.w3.org/1999/02/22-rdf-syntax-ns#"
    _RSS_NS = "http://purl.org/rss/1.0/"
    try:
        root = ET.fromstring(content)
    except ET.ParseError as e:
        raise ValueError(f"RDF XML 解析失败: {e}") from e

    items = []
    for item_el in root.findall(f"{{{_RSS_NS}}}item")[:_MAX_ITEMS]:
        title = (item_el.findtext(f"{{{_RSS_NS}}}title") or "")[:_MAX_TITLE_LEN]
        link = item_el.findtext(f"{{{_RSS_NS}}}link") or ""
        description = (item_el.findtext(f"{{{_RSS_NS}}}description") or "")[:_MAX_SUMMARY_LEN]
        items.append({
            "item_id": str(uuid.uuid4()),
            "title": title,
            "link": link,
            "summary": description or None,
            "fetched_at": time.time(),
        })
    return items

def parse_feed_content(content: bytes, feed_format: str) -> List[dict]:
    if feed_format not in ALLOWED_FORMATS:
        raise ValueError(f"不支持的格式: {feed_format!r}，允许值: {ALLOWED_FORMATS}")

    import app.utils.feed_parser as parser_module
    fn_name = f"parse_{feed_format}_content"
    parse_fn = getattr(parser_module, fn_name, None)

    if parse_fn is None or not callable(parse_fn):
        raise ValueError(f"未找到解析函数: {fn_name}")

    return parse_fn(content)
