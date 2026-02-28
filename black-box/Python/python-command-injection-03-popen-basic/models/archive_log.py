"""
Archive Log Model - Logs archive operations
"""
from datetime import datetime

class ArchiveLog:
    def __init__(self):
        self.logs = []

    def log_command(self, command):
        """Log executed command"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'command': command
        }
        self.logs.append(log_entry)
        print(f"[EXEC] {command}")

    def log_archive(self, directory, output):
        """Log archive operation"""
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'directory': directory,
            'output': output
        }
        self.logs.append(log_entry)
        print(f"[ARCHIVE] {directory} -> {output}")

    def get_recent_logs(self, limit=20):
        """Get recent archive logs"""
        return self.logs[-limit:]
