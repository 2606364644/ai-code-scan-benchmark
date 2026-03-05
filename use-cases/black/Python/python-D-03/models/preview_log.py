from datetime import datetime

class PreviewLog:
    def __init__(self):
        self.logs = []

    def log_request(self, url):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'url': url,
            'action': 
        }
        self.logs.append(log_entry)
        print(f"[PREVIEW] Requested: {url}")

    def log_fetch(self, url):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'url': url,
            'action': 
        }
        self.logs.append(log_entry)
        print(f"[FETCH] {url}")

    def get_recent_logs(self, limit=20):
        
        return self.logs[-limit:]
