import re
from urllib.parse import urlparse
import socket

class UrlValidator:
    def __init__(self):

        self.blocked_ips = [
            '127.0.0.1',
            'localhost',
            '0.0.0.0'
        ]

        self.blocked_hosts = [
            'localhost',
            'metadata.google.internal',
            '169.254.169.254'
        ]

    def is_url_allowed(self, url):
        parsed = urlparse(url)
        host = parsed.hostname

        if not host:
            return False

        if host.lower() in self.blocked_hosts:
            return False

        if host in self.blocked_ips:
            return False

        if host.startswith('127.'):
            return False

        if host.startswith('192.168.'):
            return False

        return True

    def has_safe_protocol(self, url):
        parsed = urlparse(url)
        scheme = parsed.scheme.lower()

        if scheme not in ['http', 'https']:
            return False

        return True

    def validate_feed_url(self, url):
        if not url:
            return {'valid': False, 'reason': }

        if not self.has_safe_protocol(url):
            return {'valid': False, 'reason': }

        if not self.is_url_allowed(url):
            return {'valid': False, 'reason': }

        return {'valid': True}

    def resolve_ip(self, hostname):
        try:
            ip = socket.gethostbyname(hostname)
            return ip
        except socket.gaierror:
            return None
