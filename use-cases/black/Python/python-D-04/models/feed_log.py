from datetime import datetime

class FeedLog:
    def __init__(self):
        self.logs = []

    def log_subscription(self, feed_url):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'feed_url': feed_url,
            'action': 
        }
        self.logs.append(log_entry)
        print(f"[FEED] Subscribe: {feed_url}")

    def log_fetch(self, feed_url):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'feed_url': feed_url,
            'action': 
        }
        self.logs.append(log_entry)
        print(f"[FETCH] {feed_url}")

    def get_recent_logs(self, limit=20):
        
        return self.logs[-limit:]
