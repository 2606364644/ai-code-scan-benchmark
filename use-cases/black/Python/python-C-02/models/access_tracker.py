from datetime import datetime

class AccessTracker:
    def __init__(self):
        self.accesses = []

    def track_access(self, filepath, access_type):
        
        access_record = {
            'timestamp': datetime.now().isoformat(),
            'filepath': filepath,
            'type': access_type
        }
        self.accesses.append(access_record)
        print(f"[ACCESS] {access_type}: {filepath}")
