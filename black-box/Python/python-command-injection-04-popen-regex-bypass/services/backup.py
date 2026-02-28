"""
Backup Service - Handles directory backup operations
SINK: Executes OS commands with user input via os.popen
"""
import os
from models.backup_log import BackupLog

class BackupService:
    def __init__(self):
        self.backup_log = BackupLog()

    def backup_directory(self, source_dir, backup_name):
        """
        SINK: Command injection via source_dir parameter
        Uses os.popen() with unsanitized input
        """
        # VULNERABILITY: Direct string interpolation in shell command
        command = f"tar -czf {backup_name} {source_dir}"

        self.backup_log.log_command(command)

        try:
            # VULNERABILITY: os.popen executes command through shell
            # Newline character in source_dir acts as command separator
            pipe = os.popen(command)
            output = pipe.read()
            pipe.close()

            return output if output else "Backup created successfully"

        except Exception as e:
            return f"Error: {str(e)}"
