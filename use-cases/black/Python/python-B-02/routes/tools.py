from services.network import NetworkService
from utils.command_sanitizer import CommandSanitizer

class ToolsController:
    def __init__(self):
        self.network_service = NetworkService()
        self.sanitizer = CommandSanitizer()

    def perform_dns_lookup(self, domain, record_type):
        if not domain:
            return {"error": }

        sanitized_domain = self.sanitizer.sanitize_domain(domain)

        allowed_types = ['A', 'AAAA', 'MX', 'TXT', 'CNAME', 'NS']
        if record_type not in allowed_types:
            record_type = 'A'

        result = self.network_service.lookup_dns(sanitized_domain, record_type)

        return {
            "success": True,
            "domain": sanitized_domain,
            "type": record_type,
            "records": result
        }
