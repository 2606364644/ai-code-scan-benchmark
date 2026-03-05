from datetime import datetime

class DownloadLog:
    def __init__(self):
        self.logs = []

    def log_download(self, file_path):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'file_path': file_path,
            'action': 
        }
        self.logs.append(log_entry)
        print(f"[DOWNLOAD] Requested: {file_path}")

    def log_access(self, full_path, action):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'full_path': full_path,
            'action': action
        }
        self.logs.append(log_entry)
        print(f"[ACCESS] {action}: {full_path}")

    def get_recent_logs(self, limit=20):
        
        return self.logs[-limit:]
