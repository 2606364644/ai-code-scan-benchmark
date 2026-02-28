"""
Application Logger - Simple logging utility
"""
from datetime import datetime

class ApplicationLogger:
    def log_search(self, message):
        """Log search operations"""
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        print(f"[{timestamp}] SEARCH: {message}")

    def log_access(self, message):
        """Log data access"""
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        print(f"[{timestamp}] ACCESS: {message}")

    def log_error(self, message):
        """Log errors"""
        timestamp = datetime.now().strftime("%Y-%m-%d %H:%M:%S")
        print(f"[{timestamp}] ERROR: {message}")
