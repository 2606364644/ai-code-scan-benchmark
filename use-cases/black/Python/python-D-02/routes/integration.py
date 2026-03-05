from services.external_request import ExternalRequestService
from utils.url_validator import UrlValidator

class IntegrationController:
    def __init__(self):
        self.request_service = ExternalRequestService()
        self.validator = UrlValidator()

    def register_callback(self, callback_url, event_type):
        if not callback_url:
            return {"error": }

        if not self.validator.is_url_allowed(callback_url):
            return {"error": }

        if not self.validator.has_safe_protocol(callback_url):
            return {"error": }

        result = self.request_service.register_and_test_callback(
            callback_url,
            event_type
        )

        return {
            "success": True,
            "callback_id": result.get('callback_id'),
            "test_status": result.get('test_status')
        }
