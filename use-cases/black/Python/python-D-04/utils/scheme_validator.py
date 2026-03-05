from urllib.parse import urlparse

ALLOWED_SCHEMES = {'http', 'https'}

class SchemeValidator:
    def validate_scheme(self, url):
        if not url:
            return False, "URL is required"

        try:
            parsed = urlparse(url)
            scheme = parsed.scheme.lower()

            if scheme not in ALLOWED_SCHEMES:
                return False, f"URL scheme not allowed. Only {', '.join(ALLOWED_SCHEMES)} are permitted"

            return True, None

        except Exception:
            return False, "Invalid URL format"

    def get_allowed_schemes(self):
        
        return ALLOWED_SCHEMES
