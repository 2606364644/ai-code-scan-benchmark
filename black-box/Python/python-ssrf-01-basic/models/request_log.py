"""
Request Log Model - Logs outbound HTTP requests
"""
from datetime import datetime

class RequestLog:
    def __init__(self):
        self.logs = []

    def log_outbound_request(self, url, method, payload):
        """Log outbound HTTP request"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'url': url,
            'method': method,
            'payload': str(payload)[:200] if payload else None
        }
        self.logs.append(log_entry)
        print(f"[REQUEST] {method} {url}")

    def log_response(self, url, status_code):
        """Log response status"""
        print(f"[RESPONSE] {url} -> {status_code}")

    def log_error(self, url, error):
        """Log request error"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'url': url,
            'error': error
        }
        self.logs.append(log_entry)
        print(f"[ERROR] {url}: {error}")

    def get_recent_logs(self, limit=10):
        """Get recent log entries"""
        return self.logs[-limit:]
