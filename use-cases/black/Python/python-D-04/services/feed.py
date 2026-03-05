import urllib.request
from urllib.request import Request
from models.feed_log import FeedLog

class FeedService:
    def __init__(self):
        self.feed_log = FeedLog()
        self.timeout = 10

    def fetch_feed(self, feed_url):
        try:
            self.feed_log.log_fetch(feed_url)

            req = Request(feed_url)
            with urllib.request.urlopen(req, timeout=self.timeout) as response:
                content = response.read(4096).decode('utf-8', errors='replace')

            return content

        except urllib.error.URLError as e:
            return f"Request failed: {str(e)}"
        except Exception as e:
            return f"Error: {str(e)}"
