"""
Report Controller - Handles report generation requests
"""
from services.report import ReportService
from utils.security_checker import SecurityChecker

class ReportController:
    def __init__(self):
        self.report_service = ReportService()
        self.security_checker = SecurityChecker()

    def generate_dynamic_report(self, table_name, sort_field, filters):
        """
        Propagation: Validates against simple blacklist but allows bypass
        """
        # Partial defense: Check for obvious SQL keywords
        if not self.security_checker.is_safe_identifier(table_name):
            return {"error": "Invalid table name"}

        if not self.security_checker.is_safe_identifier(sort_field):
            return {"error": "Invalid sort field"}

        # Whitelist check - but limited
        allowed_tables = ['sales', 'orders', 'products', 'customers', 'invoices']
        if table_name not in allowed_tables:
            return {"error": f"Table {table_name} not allowed"}

        # Pass to service layer
        report_data = self.report_service.build_report(
            table_name, sort_field, filters
        )

        return {
            "success": True,
            "table": table_name,
            "data": report_data
        }
