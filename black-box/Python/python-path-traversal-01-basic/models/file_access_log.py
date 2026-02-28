"""
File Access Log Model - Logs file access operations
"""
from datetime import datetime

class FileAccessLog:
    def __init__(self):
        self.logs = []

    def log_access(self, filepath, operation):
        """Log file access operation"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'filepath': filepath,
            'operation': operation
        }
        self.logs.append(log_entry)
        print(f"[FILE ACCESS] {operation}: {filepath}")
