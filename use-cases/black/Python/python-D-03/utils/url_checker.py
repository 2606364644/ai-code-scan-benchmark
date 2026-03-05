from urllib.parse import urlparse

class UrlChecker:
    def validate_url(self, url):
        if not url:
            return False, "URL is required"

        try:
            parsed = urlparse(url)
            if not parsed.scheme:
                return False, "Invalid URL: missing scheme"

            return True, None

        except Exception:
            return False, "Invalid URL format"

    def extract_scheme(self, url):
        
        try:
            return urlparse(url).scheme
        except Exception:
            return ''
