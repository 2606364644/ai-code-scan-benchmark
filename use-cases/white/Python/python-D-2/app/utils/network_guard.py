

import socket
import ipaddress
import logging
import re
from urllib.parse import urlparse
from typing import Tuple, Optional

logger = logging.getLogger(__name__)

ALLOWED_SCHEMES = {"http", "https"}

_BLOCKED_NETWORKS = [
    ipaddress.ip_network("10.0.0.0/8"),
    ipaddress.ip_network("172.16.0.0/12"),
    ipaddress.ip_network("192.168.0.0/16"),
    ipaddress.ip_network("127.0.0.0/8"),
    ipaddress.ip_network("169.254.0.0/16"),
    ipaddress.ip_network("0.0.0.0/8"),
    ipaddress.ip_network("100.64.0.0/10"),
    ipaddress.ip_network("198.18.0.0/15"),
    ipaddress.ip_network("198.51.100.0/24"),
    ipaddress.ip_network("203.0.113.0/24"),
    ipaddress.ip_network("224.0.0.0/4"),
    ipaddress.ip_network("240.0.0.0/4"),
    ipaddress.ip_network("::1/128"),
    ipaddress.ip_network("fc00::/7"),
    ipaddress.ip_network("fe80::/10"),
]

_BLOCKED_HOSTNAMES = {
    "localhost",
    "metadata.google.internal",
    "169.254.169.254",
}

MAX_REDIRECTS = 3

def _resolve_host_ips(hostname: str) -> list:
    
    try:
        results = socket.getaddrinfo(hostname, None)
        return [r[4][0] for r in results]
    except socket.gaierror as e:
        logger.warning("DNS 解析失败: %s, error: %s", hostname, str(e))
        return []

def _is_ip_blocked(ip_str: str) -> bool:
    
    try:
        addr = ipaddress.ip_address(ip_str)
        return any(addr in net for net in _BLOCKED_NETWORKS)
    except ValueError:
        return True

def check_url_safe(url: str) -> Tuple[bool, str]:
    if not url or len(url) > 4096:
        return False, "URL 为空或超长"

    try:
        parsed = urlparse(url)
    except Exception:
        return False, "URL 解析失败"

    if parsed.scheme not in ALLOWED_SCHEMES:
        return False, f"不支持的协议 {parsed.scheme}"

    hostname = parsed.hostname
    if not hostname:
        return False, "缺少有效 hostname"

    if hostname.lower() in _BLOCKED_HOSTNAMES:
        logger.warning("拒绝访问特殊主机名: %s", hostname)
        return False, f"主机名 {hostname} 被禁止访问"

    try:
        addr = ipaddress.ip_address(hostname)
        if _is_ip_blocked(hostname):
            logger.warning("拒绝访问内网/保留 IP: %s", hostname)
            return False, f"IP 地址 {hostname} 不在可访问范围内"

        return True, ""
    except ValueError:
        pass

    ips = _resolve_host_ips(hostname)
    if not ips:
        return False, f"域名 {hostname} 无法解析"

    for ip in ips:
        if _is_ip_blocked(ip):
            logger.warning(
                "域名 %s 解析到内网/保留 IP: %s，拒绝访问",
                hostname,
                ip,
            )
            return False, f"域名 {hostname} 解析到受限 IP {ip}"

    return True, ""
