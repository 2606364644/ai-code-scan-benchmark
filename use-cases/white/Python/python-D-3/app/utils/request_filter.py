

import socket
import ipaddress
import logging
import urllib.request
import urllib.error
from urllib.parse import urlparse
from typing import Tuple, Optional
import http.client

logger = logging.getLogger(__name__)

ALLOWED_SCHEMES = {"http", "https"}

ALLOWED_CONTENT_TYPES = {
    "image/jpeg", "image/png", "image/gif", "image/webp",
}

_PRIVATE_NETWORKS = [
    ipaddress.ip_network("10.0.0.0/8"),
    ipaddress.ip_network("172.16.0.0/12"),
    ipaddress.ip_network("192.168.0.0/16"),
    ipaddress.ip_network("127.0.0.0/8"),
    ipaddress.ip_network("169.254.0.0/16"),
    ipaddress.ip_network("0.0.0.0/8"),
    ipaddress.ip_network("100.64.0.0/10"),
    ipaddress.ip_network("::1/128"),
    ipaddress.ip_network("fc00::/7"),
    ipaddress.ip_network("fe80::/10"),
]

_BLOCKED_PORTS = {22, 23, 25, 110, 143, 3306, 5432, 6379, 8080, 9200, 27017}

def _check_ip_safe(ip_str: str) -> Tuple[bool, str]:
    
    try:
        addr = ipaddress.ip_address(ip_str)
    except ValueError:
        return False, f"无效的 IP 地址: {ip_str}"

    for net in _PRIVATE_NETWORKS:
        if addr in net:
            return False, f"IP {ip_str} 属于私有/保留地址段 {net}"

    return True, ""

def validate_url_pre_request(url: str) -> Tuple[bool, str]:
    if not url:
        return False, "URL 为空"

    try:
        parsed = urlparse(url)
    except Exception:
        return False, "URL 格式错误"

    if parsed.scheme not in ALLOWED_SCHEMES:
        return False, f"不允许的协议: {parsed.scheme}"

    hostname = parsed.hostname
    if not hostname:
        return False, "缺少 hostname"

    port = parsed.port
    if port and port in _BLOCKED_PORTS:
        return False, f"端口 {port} 不允许访问"

    try:
        ipaddress.ip_address(hostname)
        safe, reason = _check_ip_safe(hostname)
        if not safe:
            logger.warning("直接 IP 访问被拦截: %s, reason: %s", hostname, reason)
        return safe, reason
    except ValueError:
        pass

    try:
        addr_infos = socket.getaddrinfo(hostname, None, proto=socket.IPPROTO_TCP)
        resolved_ips = list({info[4][0] for info in addr_infos})
    except socket.gaierror as e:
        return False, f"DNS 解析失败: {str(e)}"

    if not resolved_ips:
        return False, "域名解析结果为空"

    for ip in resolved_ips:
        safe, reason = _check_ip_safe(ip)
        if not safe:
            logger.warning(
                "域名 %s 解析到受限 IP %s，拦截请求: %s",
                hostname, ip, reason,
            )
            return False, f"域名解析到受限地址: {reason}"

    return True, ""

class SSRFSafeOpener:

    def __init__(self, max_redirects: int = 3, timeout: int = 15):
        self.max_redirects = max_redirects
        self.timeout = timeout

    def fetch(self, url: str, max_size: int = 10 * 1024 * 1024) -> Tuple[bytes, str, int]:
        current_url = url
        redirects = 0

        while redirects <= self.max_redirects:

            safe, reason = validate_url_pre_request(current_url)
            if not safe:
                raise PermissionError(f"URL 安全校验失败: {reason}")

            req = urllib.request.Request(
                current_url,
                headers={
                    "User-Agent": ,
                },
            )

            try:

                opener = urllib.request.build_opener(
                    urllib.request.HTTPRedirectHandler.__new__(
                        type("NoRedirect", (urllib.request.BaseHandler,), {
                            "http_error_301": lambda s, r, fp, c, msg, hdrs: None,
                            "http_error_302": lambda s, r, fp, c, msg, hdrs: None,
                            "http_error_303": lambda s, r, fp, c, msg, hdrs: None,
                        })
                    )
                )
                response = opener.open(req, timeout=self.timeout)
            except urllib.error.HTTPError as e:
                if e.code in (301, 302, 303, 307, 308):
                    location = e.headers.get("Location")
                    if not location:
                        raise ValueError("重定向响应缺少 Location 头")
                    current_url = location
                    redirects += 1
                    continue
                raise

            content_type = response.headers.get("Content-Type", "").split(";")[0].strip()
            status_code = response.status

            content = response.read(max_size + 1)
            if len(content) > max_size:
                raise ValueError(f"响应体超过大小限制 {max_size} 字节")

            return content, content_type, status_code

        raise ValueError(f"重定向次数超过限制 {self.max_redirects}")
