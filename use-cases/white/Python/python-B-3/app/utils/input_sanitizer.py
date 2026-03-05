

import re
import ipaddress
import logging
from typing import Tuple, Optional

logger = logging.getLogger(__name__)

_IPV4_PATTERN = re.compile(
    r'^(\d{1,3})\.(\d{1,3})\.(\d{1,3})\.(\d{1,3})$'
)

_HOSTNAME_PATTERN = re.compile(
    r'^(?:[a-zA-Z0-9](?:[a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)*[a-zA-Z0-9](?:[a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?$'
)

_PORT_MIN = 1
_PORT_MAX = 65535

_ALLOWED_DIG_TYPES = {"A", "AAAA", "MX", "NS", "TXT", "CNAME", "SOA", "PTR"}

_PING_COUNT_MIN = 1
_PING_COUNT_MAX = 10

_TRACEROUTE_MAX_HOPS_MIN = 1
_TRACEROUTE_MAX_HOPS_MAX = 30

def sanitize_host(host: str) -> Tuple[bool, str, str]:
    if not host or not isinstance(host, str):
        return False, "", "host 不能为空"

    host = host.strip()

    if len(host) > 253:
        return False, "", "host 长度超出限制"

    try:
        addr = ipaddress.ip_address(host)
        return True, str(addr), ""
    except ValueError:
        pass

    if not _HOSTNAME_PATTERN.match(host):
        logger.warning("非法主机名格式，可能包含注入字符: %r", host)
        return False, "", f"主机名格式非法: {host!r}（只允许字母、数字、连字符和点）"

    return True, host.lower(), ""

def sanitize_ping_options(options: dict) -> Tuple[bool, dict, str]:
    
    count = options.get("count", 4)
    try:
        count = int(count)
    except (ValueError, TypeError):
        return False, {}, "count 必须是整数"

    if not (_PING_COUNT_MIN <= count <= _PING_COUNT_MAX):
        return False, {}, f"count 须在 {_PING_COUNT_MIN}~{_PING_COUNT_MAX} 之间"

    return True, {"count": count}, ""

def sanitize_traceroute_options(options: dict) -> Tuple[bool, dict, str]:
    
    max_hops = options.get("max_hops", 15)
    try:
        max_hops = int(max_hops)
    except (ValueError, TypeError):
        return False, {}, "max_hops 必须是整数"

    if not (_TRACEROUTE_MAX_HOPS_MIN <= max_hops <= _TRACEROUTE_MAX_HOPS_MAX):
        return False, {}, f"max_hops 须在 {_TRACEROUTE_MAX_HOPS_MIN}~{_TRACEROUTE_MAX_HOPS_MAX} 之间"

    return True, {"max_hops": max_hops}, ""

def sanitize_dig_options(options: dict) -> Tuple[bool, dict, str]:
    
    query_type = options.get("type", "A").upper()
    if query_type not in _ALLOWED_DIG_TYPES:
        return False, {}, f"不支持的查询类型: {query_type}，允许: {_ALLOWED_DIG_TYPES}"

    return True, {"type": query_type}, ""
