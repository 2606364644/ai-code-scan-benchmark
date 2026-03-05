import os
from models.backup_log import BackupLog

class BackupService:
    def __init__(self):
        self.backup_log = BackupLog()

    def backup_directory(self, source_dir, backup_name):

        command = f"tar -czf {backup_name} {source_dir}"

        self.backup_log.log_command(command)

        try:

            pipe = os.popen(command)
            output = pipe.read()
            pipe.close()

            return output if output else "Backup created successfully"

        except Exception as e:
            return f"Error: {str(e)}"
