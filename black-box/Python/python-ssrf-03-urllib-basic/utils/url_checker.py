"""
URL Checker - Minimal URL validation
WEAKNESS: Only checks if scheme is non-empty, allows file:// and internal URLs
"""
from urllib.parse import urlparse

class UrlChecker:
    def validate_url(self, url):
        """
        Validate URL by checking if it can be parsed and has a scheme
        VULNERABILITY: Only verifies scheme is non-empty,
        does not restrict to safe schemes or block internal addresses.
        Allows file:// to read local files, and http(s):// to internal services.
        """
        if not url:
            return False, "URL is required"

        try:
            parsed = urlparse(url)
            if not parsed.scheme:
                return False, "Invalid URL: missing scheme"

            # WEAKNESS: Does not validate scheme is safe (allows file://, ftp://, etc.)
            # WEAKNESS: Does not block internal/private IP addresses
            return True, None

        except Exception:
            return False, "Invalid URL format"

    def extract_scheme(self, url):
        """Extract scheme from URL"""
        try:
            return urlparse(url).scheme
        except Exception:
            return ''
