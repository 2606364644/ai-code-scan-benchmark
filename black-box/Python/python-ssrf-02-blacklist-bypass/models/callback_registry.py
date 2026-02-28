"""
Callback Registry Model - Stores registered callbacks
"""
from datetime import datetime

class CallbackRegistry:
    def __init__(self):
        self.callbacks = {}

    def save_callback(self, callback_id, url, event_type):
        """Save callback registration"""
        self.callbacks[callback_id] = {
            'url': url,
            'event_type': event_type,
            'registered_at': datetime.now().isoformat(),
            'status': 'active'
        }

    def get_callback(self, callback_id):
        """Retrieve callback by ID"""
        return self.callbacks.get(callback_id)

    def get_callbacks_by_event(self, event_type):
        """Get all callbacks for specific event type"""
        return [
            cb for cb in self.callbacks.values()
            if cb['event_type'] == event_type and cb['status'] == 'active'
        ]

    def deactivate_callback(self, callback_id):
        """Deactivate a callback"""
        if callback_id in self.callbacks:
            self.callbacks[callback_id]['status'] = 'inactive'
