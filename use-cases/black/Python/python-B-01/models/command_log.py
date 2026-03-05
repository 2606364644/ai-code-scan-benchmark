from datetime import datetime

class CommandLog:
    def __init__(self):
        self.logs = []

    def log_command(self, command):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'command': command
        }
        self.logs.append(log_entry)
        print(f"[EXEC] {command}")

    def get_recent_logs(self, limit=20):
        
        return self.logs[-limit:]

    def clear_logs(self):
        
        self.logs = []
