from services.http import HttpService
from utils.url_parser import UrlParser

class WebhookController:
    def __init__(self):
        self.http_service = HttpService()
        self.url_parser = UrlParser()

    def trigger_webhook(self, webhook_url, payload):

        if not webhook_url:
            return {"error": }

        parsed = self.url_parser.parse(webhook_url)

        if not parsed.get('scheme'):
            return {"error": }

        response = self.http_service.send_webhook_request(
            webhook_url,
            payload
        )

        return {
            "success": True,
            "status_code": response.get('status_code'),
            "response": response.get('body')
        }
