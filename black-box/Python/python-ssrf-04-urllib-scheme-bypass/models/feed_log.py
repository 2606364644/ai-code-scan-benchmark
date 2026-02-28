"""
Feed Log Model - Logs RSS feed subscription requests
"""
from datetime import datetime

class FeedLog:
    def __init__(self):
        self.logs = []

    def log_subscription(self, feed_url):
        """Log feed subscription request"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'feed_url': feed_url,
            'action': 'subscribe'
        }
        self.logs.append(log_entry)
        print(f"[FEED] Subscribe: {feed_url}")

    def log_fetch(self, feed_url):
        """Log actual feed fetch operation"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'feed_url': feed_url,
            'action': 'fetch'
        }
        self.logs.append(log_entry)
        print(f"[FETCH] {feed_url}")

    def get_recent_logs(self, limit=20):
        """Get recent feed logs"""
        return self.logs[-limit:]
