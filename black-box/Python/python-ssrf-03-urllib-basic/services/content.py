"""
Content Service - Fetches content from URLs
SINK: Makes requests to user-controlled URLs via urllib.request.urlopen
"""
import urllib.request
from urllib.request import Request
from models.preview_log import PreviewLog

class ContentService:
    def __init__(self):
        self.preview_log = PreviewLog()
        self.timeout = 10

    def fetch_content(self, url):
        """
        SINK: SSRF vulnerability - fetches content from user-controlled URL
        Uses urllib.request.urlopen which supports file://, http://, https://
        No restriction on internal networks or dangerous protocols
        """
        try:
            self.preview_log.log_fetch(url)

            # VULNERABILITY: urllib.request.urlopen with user-controlled URL
            # Supports file:// protocol which allows reading local files
            req = Request(url)
            with urllib.request.urlopen(req, timeout=self.timeout) as response:
                content = response.read(4096).decode('utf-8', errors='replace')

            return content

        except urllib.error.URLError as e:
            return f"Request failed: {str(e)}"
        except Exception as e:
            return f"Error: {str(e)}"
