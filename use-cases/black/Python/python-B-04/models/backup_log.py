from datetime import datetime

class BackupLog:
    def __init__(self):
        self.logs = []

    def log_command(self, command):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'command': command
        }
        self.logs.append(log_entry)
        print(f"[EXEC] {command}")

    def log_backup(self, source, backup_name):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'source': source,
            'backup_name': backup_name
        }
        self.logs.append(log_entry)
        print(f"[BACKUP] {source} -> {backup_name}")

    def get_recent_logs(self, limit=20):
        
        return self.logs[-limit:]
