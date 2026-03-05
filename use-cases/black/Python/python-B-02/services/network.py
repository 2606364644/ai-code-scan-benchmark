import subprocess
import os
from models.execution_log import ExecutionLog

class NetworkService:
    def __init__(self):
        self.execution_log = ExecutionLog()

    def lookup_dns(self, domain, record_type):

        if os.name == 'nt':
            command = f"nslookup -type={record_type} {domain}"
        else:
            command = f"dig {domain} {record_type} +short"

        self.execution_log.log_execution(command, 'dns_lookup')

        try:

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
