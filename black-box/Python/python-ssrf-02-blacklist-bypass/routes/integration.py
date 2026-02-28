"""
Integration Controller - Handles external service integrations
Includes partial defense mechanisms
"""
from services.external_request import ExternalRequestService
from utils.url_validator import UrlValidator

class IntegrationController:
    def __init__(self):
        self.request_service = ExternalRequestService()
        self.validator = UrlValidator()

    def register_callback(self, callback_url, event_type):
        """
        Propagation: Validates URL against blacklist before registration
        """
        if not callback_url:
            return {"error": "Callback URL is required"}

        # Partial defense: Blacklist validation
        if not self.validator.is_url_allowed(callback_url):
            return {"error": "URL is not allowed"}

        # Check protocol
        if not self.validator.has_safe_protocol(callback_url):
            return {"error": "Only HTTP/HTTPS protocols are allowed"}

        # Pass to service layer
        result = self.request_service.register_and_test_callback(
            callback_url,
            event_type
        )

        return {
            "success": True,
            "callback_id": result.get('callback_id'),
            "test_status": result.get('test_status')
        }
