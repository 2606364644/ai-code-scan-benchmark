"""
Download Log Model - Logs file download operations
"""
from datetime import datetime

class DownloadLog:
    def __init__(self):
        self.logs = []

    def log_download(self, file_path):
        """Log download request"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'file_path': file_path,
            'action': 'request'
        }
        self.logs.append(log_entry)
        print(f"[DOWNLOAD] Requested: {file_path}")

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
        """Get recent download logs"""
        return self.logs[-limit:]
