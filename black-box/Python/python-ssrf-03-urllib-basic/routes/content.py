"""
Content Controller - Handles content preview requests
"""
from services.content import ContentService
from utils.url_checker import UrlChecker
from models.preview_log import PreviewLog

class ContentController:
    def __init__(self):
        self.content_service = ContentService()
        self.url_checker = UrlChecker()
        self.preview_log = PreviewLog()

    def fetch_preview(self, url):
        """
        Propagation: Only checks URL is parseable with non-empty scheme
        """
        # Weak validation - only checks if URL has a scheme
        is_valid, error = self.url_checker.validate_url(url)
        if not is_valid:
            return {"error": error}

        self.preview_log.log_request(url)

        # Pass to service layer
        result = self.content_service.fetch_content(url)

        return {
            "success": True,
            "url": url,
            "content": result
        }
