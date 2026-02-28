"""
Report Controller - Request handling layer
Extracts parameters, simulates role-based access control
No validation on sort_field or sort_dir - both passed directly to service
"""
from flask import request
from services.report_service import ReportService
from utils.auth_helper import get_current_user
from utils.audit_logger import audit_log

PAGE_SIZE = 20


class ReportController:
    def __init__(self):
        self.service = ReportService()

    def get_employee_report(self, sort_field, sort_dir, department, page):
        """
        Controller: RBAC check, parameter normalization, delegates to service
        No validation applied to sort_field or sort_dir - both are user-controlled
        """
        # Simulate role-based access check
        auth_header = request.headers.get('Authorization', 'Bearer report-viewer')
        user = get_current_user(auth_header)
        if user.get('role') not in ('admin', 'report_viewer', 'manager'):
            return {'error': 'Forbidden', 'code': 403}

        audit_log('employee_report_access', user.get('username', 'unknown'), {
            'sort_field': sort_field,
            'department': department,
        })

        try:
            page_num = max(1, int(page))
        except (ValueError, TypeError):
            page_num = 1

        offset = (page_num - 1) * PAGE_SIZE

        # No validation on sort_field or sort_dir - directly passed to service
        return self.service.build_employee_report(sort_field, sort_dir, department, PAGE_SIZE, offset)
