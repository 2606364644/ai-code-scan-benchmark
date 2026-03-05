from datetime import datetime

class FileAccessLog:
    def __init__(self):
        self.logs = []

    def log_access(self, filepath, operation):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'filepath': filepath,
            'operation': operation
        }
        self.logs.append(log_entry)
        print(f"[FILE ACCESS] {operation}: {filepath}")
