"""
URL Validator - Provides blacklist-based validation
WEAKNESS: Blacklist approach can be bypassed
"""
import re
from urllib.parse import urlparse
import socket

class UrlValidator:
    def __init__(self):
        # Blacklist of internal IP ranges (INCOMPLETE)
        self.blocked_ips = [
            '127.0.0.1',
            'localhost',
            '0.0.0.0'
        ]

        # Blacklist of dangerous hostnames
        self.blocked_hosts = [
            'localhost',
            'metadata.google.internal',
            '169.254.169.254'
        ]

    def is_url_allowed(self, url):
        """
        Blacklist-based validation
        WEAKNESS: Can be bypassed with:
        - Alternative IP representations (0x7f000001, 2130706433)
        - DNS rebinding
        - URL encoding
        - Redirect chains
        """
        parsed = urlparse(url)
        host = parsed.hostname

        if not host:
            return False

        # Check against blocked hostnames
        if host.lower() in self.blocked_hosts:
            return False

        # Check against blocked IPs (incomplete check)
        if host in self.blocked_ips:
            return False

        # Simple check for 127.x.x.x (can be bypassed)
        if host.startswith('127.'):
            return False

        # Check for 192.168.x.x (incomplete - doesn't catch all private ranges)
        if host.startswith('192.168.'):
            return False

        # WEAKNESS: Doesn't check for:
        # - 10.x.x.x
        # - 172.16-31.x.x
        # - Alternative IP encodings
        # - DNS that resolves to internal IPs

        return True

    def has_safe_protocol(self, url):
        """
        Check if protocol is HTTP/HTTPS
        WEAKNESS: Doesn't prevent all dangerous protocols
        """
        parsed = urlparse(url)
        scheme = parsed.scheme.lower()

        # Only allow http and https
        if scheme not in ['http', 'https']:
            return False

        return True

    def validate_feed_url(self, url):
        """
        Validate RSS feed URL
        WEAKNESS: Same blacklist issues
        """
        if not url:
            return {'valid': False, 'reason': 'URL is required'}

        if not self.has_safe_protocol(url):
            return {'valid': False, 'reason': 'Invalid protocol'}

        if not self.is_url_allowed(url):
            return {'valid': False, 'reason': 'URL not allowed'}

        return {'valid': True}

    def resolve_ip(self, hostname):
        """
        Resolve hostname to IP
        NOTE: This is vulnerable to TOCTOU (Time-of-check-time-of-use)
        DNS can change between check and actual request
        """
        try:
            ip = socket.gethostbyname(hostname)
            return ip
        except socket.gaierror:
            return None
