"""
Report Service - Business logic layer
Builds employee reports with aggregation and formatting
"""
from models.employee_model import EmployeeModel


class ReportService:
    def __init__(self):
        self.model = EmployeeModel()

    def build_employee_report(self, sort_field, sort_dir, department, limit, offset):
        """
        Service: fetches data, computes summary stats, formats report
        Passes sort_field and sort_dir unchanged to model layer
        """
        employees = self.model.fetch_employees(sort_field, sort_dir, department, limit, offset)
        total = self.model.count_employees(department)

        summary = self._compute_summary(employees)

        return {
            'report_type': 'employee_listing',
            'department_filter': department or 'all',
            'sort_field': sort_field,
            'sort_dir': sort_dir,
            'total_records': total,
            'summary': summary,
            'records': employees,
        }

    def _compute_summary(self, employees):
        if not employees:
            return {'avg_salary': 0, 'total_headcount': 0, 'departments': []}

        salaries = [e.get('salary', 0) for e in employees if e.get('salary')]
        avg_salary = sum(salaries) / len(salaries) if salaries else 0
        departments = list({e.get('department') for e in employees if e.get('department')})

        return {
            'avg_salary': round(avg_salary, 2),
            'total_headcount': len(employees),
            'departments': departments,
        }
