"""
Webhook Controller - Handles webhook and external resource requests
"""
from services.http import HttpService
from utils.url_parser import UrlParser

class WebhookController:
    def __init__(self):
        self.http_service = HttpService()
        self.url_parser = UrlParser()

    def trigger_webhook(self, webhook_url, payload):
        """
        Propagation: Minimal validation before passing to service layer
        """
        # Weak validation - only checks if URL is not empty
        if not webhook_url:
            return {"error": "Webhook URL is required"}

        # Parse URL to extract components (but doesn't validate safety)
        parsed = self.url_parser.parse(webhook_url)

        if not parsed.get('scheme'):
            return {"error": "Invalid URL format"}

        # Pass to service layer with user-controlled URL
        response = self.http_service.send_webhook_request(
            webhook_url,
            payload
        )

        return {
            "success": True,
            "status_code": response.get('status_code'),
            "response": response.get('body')
        }
