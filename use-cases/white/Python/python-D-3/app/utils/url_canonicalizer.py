

import re
import logging
from urllib.parse import urlparse, unquote, urlunparse
from typing import Tuple, Optional

logger = logging.getLogger(__name__)

MAX_URL_LENGTH = 2048

ALLOWED_SCHEMES = {"http", "https"}

BLOCKED_PORTS = {22, 23, 25, 53, 110, 143, 3306, 5432, 6379, 8080, 9200, 27017}

_PATH_TRAVERSAL_PATTERN = re.compile(r"(\.\./|\.\.\\|%2e%2e%2f|%2e%2e/|\.\.%2f)", re.IGNORECASE)

_IPV6_PRIVATE_PREFIXES = ("::1", "fc", "fd", "fe80")

def _decode_url_repeatedly(url: str, max_rounds: int = 3) -> str:
    
    decoded = url
    for _ in range(max_rounds):
        new_decoded = unquote(decoded)
        if new_decoded == decoded:
            break
        decoded = new_decoded
    return decoded

def _check_path_traversal(path: str) -> bool:
    
    return bool(_PATH_TRAVERSAL_PATTERN.search(path))

def canonicalize(url: str) -> Tuple[Optional[str], str]:
    if not url or not isinstance(url, str):
        return None, "URL 为空或类型错误"

    url = url.strip()

    if len(url) > MAX_URL_LENGTH:
        return None, f"URL 超过最大长度 {MAX_URL_LENGTH}"

    decoded = _decode_url_repeatedly(url)
    if decoded != url:
        logger.warning("检测到 URL 编码，解码后: %s", decoded)

    try:
        parsed = urlparse(decoded)
    except Exception:
        return None, "URL 解析失败"

    scheme = parsed.scheme.lower()
    if scheme not in ALLOWED_SCHEMES:
        return None, f"不允许的协议: {scheme!r}"

    hostname = parsed.hostname
    if not hostname:
        return None, "URL 缺少 hostname"

    hostname = hostname.lower()

    if hostname.startswith("["):
        inner = hostname.strip("[]")
        for prefix in _IPV6_PRIVATE_PREFIXES:
            if inner.lower().startswith(prefix):
                return None, f"IPv6 内网地址被拒绝: {inner}"

    if _check_path_traversal(parsed.path):
        return None, "URL 路径包含穿越尝试"

    if "\x00" in url or "%00" in url.lower():
        return None, "URL 包含空字节"

    port = parsed.port
    if port and port in BLOCKED_PORTS:
        return None, f"端口 {port} 不允许"

    normalized = urlunparse((
        scheme,
        f"{hostname}{(':' + str(port)) if port else ''}",
        parsed.path or "/",
        parsed.params,
        parsed.query,
        "",
    ))
    return normalized, ""

def is_safe_redirect_url(original_url: str, redirect_url: str) -> Tuple[bool, str]:
    norm, err = canonicalize(redirect_url)
    if not norm:
        return False, f"重定向目标 URL 不合法: {err}"
    return True, ""
