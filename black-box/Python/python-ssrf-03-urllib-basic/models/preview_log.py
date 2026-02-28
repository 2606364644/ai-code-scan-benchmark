"""
Preview Log Model - Logs content preview requests
"""
from datetime import datetime

class PreviewLog:
    def __init__(self):
        self.logs = []

    def log_request(self, url):
        """Log preview request"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'url': url,
            'action': 'request'
        }
        self.logs.append(log_entry)
        print(f"[PREVIEW] Requested: {url}")

    def log_fetch(self, url):
        """Log actual fetch operation"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'url': url,
            'action': 'fetch'
        }
        self.logs.append(log_entry)
        print(f"[FETCH] {url}")

    def get_recent_logs(self, limit=20):
        """Get recent preview logs"""
        return self.logs[-limit:]
