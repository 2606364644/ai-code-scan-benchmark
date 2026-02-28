"""
External Request Service - Handles requests to external services
SINK: Makes requests after partial validation
"""
import requests
import time
import uuid
from models.callback_registry import CallbackRegistry

class ExternalRequestService:
    def __init__(self):
        self.callback_registry = CallbackRegistry()
        self.timeout = 10

    def register_and_test_callback(self, callback_url, event_type):
        """
        SINK: Registers callback and tests it with a POST request
        Blacklist validation done earlier, but can be bypassed
        """
        callback_id = str(uuid.uuid4())

        # Save callback
        self.callback_registry.save_callback(callback_id, callback_url, event_type)

        # Test callback by sending a test event
        try:
            test_payload = {
                'event': 'test',
                'callback_id': callback_id,
                'timestamp': time.time()
            }

            # VULNERABILITY: Request to user-controlled URL
            # Even though validated, blacklist can be bypassed
            response = requests.post(
                callback_url,
                json=test_payload,
                timeout=self.timeout
            )

            return {
                'callback_id': callback_id,
                'test_status': 'success',
                'status_code': response.status_code
            }

        except requests.RequestException as e:
            return {
                'callback_id': callback_id,
                'test_status': 'failed',
                'error': str(e)
            }
