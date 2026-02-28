"""
Network Service - Executes network diagnostic commands
SINK: Command injection despite filtering
"""
import subprocess
import os
from models.execution_log import ExecutionLog

class NetworkService:
    def __init__(self):
        self.execution_log = ExecutionLog()

    def lookup_dns(self, domain, record_type):
        """
        SINK: Command injection via domain parameter
        Despite sanitization, can still be exploited
        """
        # Construct nslookup/dig command
        # VULNERABILITY: Even with filtering, injection possible
        if os.name == 'nt':  # Windows
            command = f"nslookup -type={record_type} {domain}"
        else:  # Unix/Linux
            command = f"dig {domain} {record_type} +short"

        self.execution_log.log_execution(command, 'dns_lookup')

        try:
            # VULNERABILITY: shell=True with partially sanitized input
            result = subprocess.run(
                command,
                shell=True,
                capture_output=True,
                text=True,
                timeout=10
            )

            output = result.stdout
            records = [line.strip() for line in output.split('\n') if line.strip()]

            return records

        except subprocess.TimeoutExpired:
            return ["Timeout"]
        except Exception as e:
            return [f"Error: {str(e)}"]
