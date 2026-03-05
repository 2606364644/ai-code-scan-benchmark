from datetime import datetime

class RequestLog:
    def __init__(self):
        self.logs = []

    def log_outbound_request(self, url, method, payload):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'url': url,
            'method': method,
            'payload': str(payload)[:200] if payload else None
        }
        self.logs.append(log_entry)
        print(f"[REQUEST] {method} {url}")

    def log_response(self, url, status_code):
        
        print(f"[RESPONSE] {url} -> {status_code}")

    def log_error(self, url, error):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'url': url,
            'error': error
        }
        self.logs.append(log_entry)
        print(f"[ERROR] {url}: {error}")

    def get_recent_logs(self, limit=10):
        
        return self.logs[-limit:]
