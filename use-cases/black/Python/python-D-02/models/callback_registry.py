from datetime import datetime

class CallbackRegistry:
    def __init__(self):
        self.callbacks = {}

    def save_callback(self, callback_id, url, event_type):
        
        self.callbacks[callback_id] = {
            'url': url,
            'event_type': event_type,
            'registered_at': datetime.now().isoformat(),
            'status': 
        }

    def get_callback(self, callback_id):
        
        return self.callbacks.get(callback_id)

    def get_callbacks_by_event(self, event_type):
        
        return [
            cb for cb in self.callbacks.values()
            if cb['event_type'] == event_type and cb['status'] == 'active'
        ]

    def deactivate_callback(self, callback_id):
        
        if callback_id in self.callbacks:
            self.callbacks[callback_id]['status'] = 'inactive'
