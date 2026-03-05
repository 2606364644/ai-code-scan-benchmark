

import ipaddress
import logging
from typing import Optional, Tuple

logger = logging.getLogger(__name__)

_PRIVATE_NETWORKS = [
    ipaddress.ip_network("10.0.0.0/8"),
    ipaddress.ip_network("172.16.0.0/12"),
    ipaddress.ip_network("192.168.0.0/16"),
    ipaddress.ip_network("127.0.0.0/8"),
    ipaddress.ip_network("169.254.0.0/16"),
    ipaddress.ip_network("::1/128"),
    ipaddress.ip_network("fc00::/7"),
    ipaddress.ip_network("fe80::/10"),
]

_METADATA_ADDRESSES = {
    "169.254.169.254",
    "100.100.100.200",
    "fd00:ec2::254",
}

def is_private_ip(host: str) -> bool:
    try:
        addr = ipaddress.ip_address(host)
    except ValueError:

        return False

    for network in _PRIVATE_NETWORKS:
        if addr in network:
            return True
    return False

def is_metadata_service(host: str) -> bool:
    
    return host in _METADATA_ADDRESSES

def is_ip_in_cidr(host: str, cidr: str) -> bool:
    
    try:
        addr = ipaddress.ip_address(host)
        network = ipaddress.ip_network(cidr, strict=False)
        return addr in network
    except ValueError:
        return False

def parse_ip_version(host: str) -> Optional[int]:
    
    try:
        return ipaddress.ip_address(host).version
    except ValueError:
        return None

def validate_cidr(cidr: str) -> Tuple[bool, str]:
    
    try:
        ipaddress.ip_network(cidr, strict=False)
        return True, ""
    except ValueError as exc:
        return False, str(exc)

def is_globally_routable(host: str) -> bool:
    
    try:
        addr = ipaddress.ip_address(host)
        return addr.is_global
    except ValueError:

        return True
