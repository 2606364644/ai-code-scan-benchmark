"""
Scheme Validator - HTTP/HTTPS scheme whitelist validation
WEAKNESS: Only checks scheme, does not validate destination host/IP
"""
from urllib.parse import urlparse

ALLOWED_SCHEMES = {'http', 'https'}

class SchemeValidator:
    def validate_scheme(self, url):
        """
        Validate URL scheme against whitelist (http/https only)
        VULNERABILITY: Scheme whitelist does not prevent SSRF.
        Attacker can use http://169.254.169.254/ which has scheme 'http'
        and passes validation, but targets cloud metadata service.
        Also vulnerable to HTTP redirect chains leading to internal resources.
        """
        if not url:
            return False, "URL is required"

        try:
            parsed = urlparse(url)
            scheme = parsed.scheme.lower()

            if scheme not in ALLOWED_SCHEMES:
                return False, f"URL scheme not allowed. Only {', '.join(ALLOWED_SCHEMES)} are permitted"

            # WEAKNESS: Does not check if the host is an internal/private address
            # http://127.0.0.1, http://169.254.169.254, http://10.x.x.x all pass
            return True, None

        except Exception:
            return False, "Invalid URL format"

    def get_allowed_schemes(self):
        """Return set of allowed URL schemes"""
        return ALLOWED_SCHEMES
