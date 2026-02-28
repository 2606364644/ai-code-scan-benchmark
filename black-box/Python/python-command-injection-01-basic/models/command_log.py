"""
Command Log Model - Logs executed commands
"""
from datetime import datetime

class CommandLog:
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

    def get_recent_logs(self, limit=20):
        """Get recent command logs"""
        return self.logs[-limit:]

    def clear_logs(self):
        """Clear all logs"""
        self.logs = []
