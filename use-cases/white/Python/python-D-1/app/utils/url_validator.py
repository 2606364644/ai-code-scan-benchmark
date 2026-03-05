

import re
import ipaddress
import logging
from urllib.parse import urlparse
from typing import Tuple

logger = logging.getLogger(__name__)

ALLOWED_DOMAINS_WHITELIST = {
    "hooks.example-payment.com",
    "callback.partner-erp.com",
    "notify.logistics-api.net",
    "webhook.crm-saas.io",
    "events.enterprise-oa.com",
}

ALLOWED_SCHEMES = {"https"}

PRIVATE_IP_NETWORKS = [
    ipaddress.ip_network("10.0.0.0/8"),
    ipaddress.ip_network("172.16.0.0/12"),
    ipaddress.ip_network("192.168.0.0/16"),
    ipaddress.ip_network("127.0.0.0/8"),
    ipaddress.ip_network("169.254.0.0/16"),
    ipaddress.ip_network("::1/128"),
    ipaddress.ip_network("fc00::/7"),
]

DOMAIN_PATTERN = re.compile(
    r'^(?:[a-zA-Z0-9](?:[a-zA-Z0-9\-]{0,61}[a-zA-Z0-9])?\.)+[a-zA-Z]{2,}$'
)

def _is_private_ip(host: str) -> bool:
    
    try:
        addr = ipaddress.ip_address(host)
        return any(addr in net for net in PRIVATE_IP_NETWORKS)
    except ValueError:

        return False

def _is_domain_in_whitelist(host: str) -> bool:
    
    return host.lower() in ALLOWED_DOMAINS_WHITELIST

def validate_webhook_url(url: str) -> Tuple[bool, str]:
    if not url or not isinstance(url, str):
        return False, "URL 不能为空"

    if len(url) > 2048:
        return False, "URL 长度超出限制"

    try:
        parsed = urlparse(url)
    except Exception as e:
        logger.warning("URL 解析失败: %s, error: %s", url, str(e))
        return False, "URL 格式非法"

    if parsed.scheme not in ALLOWED_SCHEMES:
        return False, f"不支持的协议: {parsed.scheme}，仅允许 HTTPS"

    host = parsed.hostname
    if not host:
        return False, "URL 中缺少有效的 host"

    try:
        ipaddress.ip_address(host)

        logger.warning("拒绝 IP 地址直接访问: %s", host)
        return False, "不允许使用 IP 地址作为 Webhook 目标"
    except ValueError:
        pass

    if not DOMAIN_PATTERN.match(host):
        return False, f"域名格式非法: {host}"

    if not _is_domain_in_whitelist(host):
        logger.warning("域名不在白名单中: %s", host)
        return False, f"域名 {host} 不在允许的白名单中"

    if parsed.port and parsed.port not in (443,):
        return False, f"不允许使用非标准端口: {parsed.port}"

    return True, ""
