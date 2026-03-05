from datetime import datetime

class ArchiveLog:
    def __init__(self):
        self.logs = []

    def log_command(self, command):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'command': command
        }
        self.logs.append(log_entry)
        print(f"[EXEC] {command}")

    def log_archive(self, directory, output):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'directory': directory,
            'output': output
        }
        self.logs.append(log_entry)
        print(f"[ARCHIVE] {directory} -> {output}")

    def get_recent_logs(self, limit=20):
        
        return self.logs[-limit:]
