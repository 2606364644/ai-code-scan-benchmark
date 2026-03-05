from urllib.parse import urlparse, parse_qs

class UrlParser:
    def parse(self, url):
        try:
            parsed = urlparse(url)
            return {
                'scheme': parsed.scheme,
                'netloc': parsed.netloc,
                'path': parsed.path,
                'params': parsed.params,
                'query': parse_qs(parsed.query),
                'fragment': parsed.fragment
            }
        except Exception as e:
            return {}

    def extract_domain(self, url):
        
        parsed = urlparse(url)
        return parsed.netloc
