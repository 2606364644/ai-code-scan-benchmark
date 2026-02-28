"""
Feed Service - Fetches RSS feed content from URLs
SINK: Makes requests to user-controlled URLs via urllib.request.urlopen
"""
import urllib.request
from urllib.request import Request
from models.feed_log import FeedLog

class FeedService:
    def __init__(self):
        self.feed_log = FeedLog()
        self.timeout = 10

    def fetch_feed(self, feed_url):
        """
        SINK: SSRF vulnerability - fetches RSS feed from user-controlled URL
        Scheme whitelist (http/https) is insufficient; internal http:// URLs pass.
        http://169.254.169.254/ has scheme 'http' -> passes validation -> SSRF
        HTTP redirects to internal services also bypass the scheme check.
        """
        try:
            self.feed_log.log_fetch(feed_url)

            # VULNERABILITY: urllib.request.urlopen with user-controlled URL
            # Scheme whitelist does not prevent requests to internal services
            req = Request(feed_url)
            with urllib.request.urlopen(req, timeout=self.timeout) as response:
                content = response.read(4096).decode('utf-8', errors='replace')

            return content

        except urllib.error.URLError as e:
            return f"Request failed: {str(e)}"
        except Exception as e:
            return f"Error: {str(e)}"
