from datetime import datetime

class ExecutionLog:
    def __init__(self):
        self.logs = []

    def log_execution(self, command, operation_type):
        
        log_entry = {
            'timestamp': datetime.now().isoformat(),
            'command': command,
            'type': operation_type
        }
        self.logs.append(log_entry)
        print(f"[EXECUTE] {operation_type}: {command}")
