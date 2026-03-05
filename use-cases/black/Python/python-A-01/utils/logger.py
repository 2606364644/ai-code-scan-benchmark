from datetime import datetime

class ApplicationLogger:
    def log_search(self, message):
        
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        print(f"[{timestamp}] SEARCH: {message}")

    def log_access(self, message):
        
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        print(f"[{timestamp}] ACCESS: {message}")

    def log_error(self, message):
        
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        print(f"[{timestamp}] ERROR: {message}")
