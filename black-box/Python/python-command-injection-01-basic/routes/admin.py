"""
Admin Controller - Handles system administration operations
"""
from services.system_command import SystemCommandService
from utils.input_formatter import InputFormatter

class AdminController:
    def __init__(self):
        self.command_service = SystemCommandService()
        self.formatter = InputFormatter()

    def execute_ping(self, hostname, count):
        """
        Propagation: Minimal validation before executing ping
        """
        if not hostname:
            return {"error": "Hostname is required"}

        # Weak validation - only checks length
        if len(hostname) > 100:
            return {"error": "Hostname too long"}

        # Format count parameter
        formatted_count = self.formatter.format_number(count)

        # Pass to service layer
        result = self.command_service.ping_host(hostname, formatted_count)

        return {
            "success": True,
            "hostname": hostname,
            "output": result
        }
