import requests
from models.request_log import RequestLog

class HttpService:
    def __init__(self):
        self.request_log = RequestLog()
        self.timeout = 10

    def send_webhook_request(self, url, payload):
        try:

            self.request_log.log_outbound_request(url, 'POST', payload)

            response = requests.post(
                url,
                json=payload,
                timeout=self.timeout
            )

            result = {
                'status_code': response.status_code,
                'body': response.text[:1000]
            }

            self.request_log.log_response(url, response.status_code)
            return result

        except requests.RequestException as e:
            self.request_log.log_error(url, str(e))
            return {
                'status_code': 0,
                'body': f'Request failed: {str(e)}'
            }
