"""
System Command Service - Executes system commands
SINK: Executes OS commands with user input
"""
import subprocess
import os
from models.command_log import CommandLog

class SystemCommandService:
    def __init__(self):
        self.command_log = CommandLog()

    def ping_host(self, hostname, count):
        """
        SINK: Command injection via hostname parameter
        Uses shell=True with unsanitized input
        """
        # Construct command with user input
        # VULNERABILITY: Direct string interpolation in shell command
        if os.name == 'nt':  # Windows
            command = f"ping -n {count} {hostname}"
        else:  # Unix/Linux
            command = f"ping -c {count} {hostname}"

        self.command_log.log_command(command)

        try:
            # VULNERABILITY: shell=True with user-controlled input
            result = subprocess.run(
                command,
                shell=True,
                capture_output=True,
                text=True,
                timeout=10
            )

            output = result.stdout + result.stderr
            return output

        except subprocess.TimeoutExpired:
            return "Command timed out"
        except Exception as e:
            return f"Error: {str(e)}"
