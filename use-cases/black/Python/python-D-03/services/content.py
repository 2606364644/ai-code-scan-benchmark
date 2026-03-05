import urllib.request
from urllib.request import Request
from models.preview_log import PreviewLog

class ContentService:
    def __init__(self):
        self.preview_log = PreviewLog()
        self.timeout = 10

    def fetch_content(self, url):
        try:
            self.preview_log.log_fetch(url)

            req = Request(url)
            with urllib.request.urlopen(req, timeout=self.timeout) as response:
                content = response.read(4096).decode('utf-8', errors='replace')

            return content

        except urllib.error.URLError as e:
            return f"Request failed: {str(e)}"
        except Exception as e:
            return f"Error: {str(e)}"
