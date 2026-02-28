"""
HTTP Service - Handles HTTP requests to external services
SINK: Makes requests to user-controlled URLs
"""
import requests
from models.request_log import RequestLog

class HttpService:
    def __init__(self):
        self.request_log = RequestLog()
        self.timeout = 10

    def send_webhook_request(self, url, payload):
        """
        SINK: SSRF vulnerability - makes POST request to user-controlled URL
        No validation on URL or restrictions on internal networks
        """
        try:
            # Log the request
            self.request_log.log_outbound_request(url, 'POST', payload)

            # VULNERABILITY: Direct request to user-controlled URL
            response = requests.post(
                url,
                json=payload,
                timeout=self.timeout
            )

            result = {
                'status_code': response.status_code,
                'body': response.text[:1000]  # Limit response size
            }

            self.request_log.log_response(url, response.status_code)
            return result

        except requests.RequestException as e:
            self.request_log.log_error(url, str(e))
            return {
                'status_code': 0,
                'body': f'Request failed: {str(e)}'
            }
