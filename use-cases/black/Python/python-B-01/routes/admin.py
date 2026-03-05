from services.system_command import SystemCommandService
from utils.input_formatter import InputFormatter

class AdminController:
    def __init__(self):
        self.command_service = SystemCommandService()
        self.formatter = InputFormatter()

    def execute_ping(self, hostname, count):
        if not hostname:
            return {"error": }

        if len(hostname) > 100:
            return {"error": }

        formatted_count = self.formatter.format_number(count)

        result = self.command_service.ping_host(hostname, formatted_count)

        return {
            "success": True,
            "hostname": hostname,
            "output": result
        }
