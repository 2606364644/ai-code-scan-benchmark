

import logging
from typing import Tuple
from urllib.parse import (
    urlparse,
    urlunparse,
    quote,
    unquote,
    urlencode,
    parse_qsl,
)

logger = logging.getLogger(__name__)

_ALLOWED_SCHEMES = {"http", "https"}

_MAX_URL_LENGTH = 2048

_ALLOWED_PORTS = {80, 443, 8080, 8443, 3000, 4000, 5000, 0}

def normalize_url(url: str) -> Tuple[str, str]:
    if not url or not isinstance(url, str):
        return "", "URL 不能为空"

    url = url.strip()
    if len(url) > _MAX_URL_LENGTH:
        return "", f"URL 超过最大长度 {_MAX_URL_LENGTH}"

    try:
        decoded = unquote(url, errors="strict")
    except Exception:
        decoded = unquote(url, errors="replace")

    try:
        parsed = urlparse(decoded)
    except Exception as e:
        return "", f"URL 解析失败: {e}"

    scheme = parsed.scheme.lower()
    if scheme not in _ALLOWED_SCHEMES:
        return "", f"不支持的协议: {scheme!r}（仅允许 http/https）"

    hostname = parsed.hostname
    if not hostname:
        return "", "缺少有效的 hostname"

    hostname = hostname.lower().rstrip(".")

    if parsed.username or parsed.password:
        return "", "URL 不允许包含用户认证信息"

    port = parsed.port
    if port is not None:
        if port < 1 or port > 65535:
            return "", f"无效端口: {port}"

        if (scheme == "http" and port == 80) or (scheme == "https" and port == 443):
            port = None

    path = parsed.path or "/"
    segments = []
    for seg in path.split("/"):
        if seg == "..":
            if segments:
                segments.pop()
        elif seg != ".":
            segments.append(seg)
    normalized_path = "/".join(segments) or "/"
    if not normalized_path.startswith("/"):
        normalized_path = "/" + normalized_path

    query = ""
    if parsed.query:
        try:
            params = parse_qsl(parsed.query, keep_blank_values=True)
            query = urlencode(params)
        except Exception:
            query = parsed.query

    netloc = hostname
    if port is not None:
        netloc = f"{hostname}:{port}"

    normalized = urlunparse((scheme, netloc, normalized_path, "", query, ""))
    logger.debug("URL 规范化: %s -> %s", url, normalized)
    return normalized, ""

def is_valid_feed_url(url: str) -> bool:
    
    normalized, err = normalize_url(url)
    return err == "" and len(normalized) > 0
