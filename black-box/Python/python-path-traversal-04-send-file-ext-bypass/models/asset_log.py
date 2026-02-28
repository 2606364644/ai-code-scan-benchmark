"""
Asset Log Model - Logs asset download operations
"""
from datetime import datetime

class AssetLog:
    def __init__(self):
        self.logs = []

    def log_request(self, asset_path):
        """Log asset download request"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'asset_path': asset_path,
            'action': 'request'
        }
        self.logs.append(log_entry)
        print(f"[ASSET] Requested: {asset_path}")

    def log_access(self, full_path, action):
        """Log file access"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'full_path': full_path,
            'action': action
        }
        self.logs.append(log_entry)
        print(f"[ACCESS] {action}: {full_path}")

    def get_recent_logs(self, limit=20):
        """Get recent asset logs"""
        return self.logs[-limit:]
