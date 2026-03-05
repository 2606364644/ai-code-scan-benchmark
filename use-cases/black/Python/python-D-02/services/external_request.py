import requests
import time
import uuid
from models.callback_registry import CallbackRegistry

class ExternalRequestService:
    def __init__(self):
        self.callback_registry = CallbackRegistry()
        self.timeout = 10

    def register_and_test_callback(self, callback_url, event_type):
        callback_id = str(uuid.uuid4())

        self.callback_registry.save_callback(callback_id, callback_url, event_type)

        try:
            test_payload = {
                'event': ,
                'callback_id': callback_id,
                'timestamp': time.time()
            }

            response = requests.post(
                callback_url,
                json=test_payload,
                timeout=self.timeout
            )

            return {
                'callback_id': callback_id,
                'test_status': ,
                'status_code': response.status_code
            }

        except requests.RequestException as e:
            return {
                'callback_id': callback_id,
                'test_status': ,
                'error': str(e)
            }
