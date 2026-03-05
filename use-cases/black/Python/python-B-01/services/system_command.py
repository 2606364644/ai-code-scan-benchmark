import subprocess
import os
from models.command_log import CommandLog

class SystemCommandService:
    def __init__(self):
        self.command_log = CommandLog()

    def ping_host(self, hostname, count):

        if os.name == 'nt':
            command = f"ping -n {count} {hostname}"
        else:
            command = f"ping -c {count} {hostname}"

        self.command_log.log_command(command)

        try:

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
