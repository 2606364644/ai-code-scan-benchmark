from models.report_model import ReportModel
from utils.query_builder import QueryBuilder

class ReportService:
    def __init__(self):
        self.report_model = ReportModel()
        self.query_builder = QueryBuilder()

    _ALLOWED_FILTER_COLUMNS = {'region', 'product', 'status', 'customer_id', 'category'}

    def build_report(self, table_name, sort_field, filters):

        where_conditions = []
        params = []

        for key, value in filters.items():
            if key not in self._ALLOWED_FILTER_COLUMNS:
                continue
            where_conditions.append(f"{key} = ?")
            params.append(value)

        where_clause = " AND ".join(where_conditions) if where_conditions else "1=1"

        report_data = self.report_model.query_dynamic_table(
            table_name,
            sort_field,
            where_clause,
            params
        )

        formatted_data = self._format_report_data(report_data)

        return formatted_data

    def _format_report_data(self, data):
        
        if not data:
            return []

        formatted = []
        for row in data:
            formatted.append(dict(row))

        return formatted
