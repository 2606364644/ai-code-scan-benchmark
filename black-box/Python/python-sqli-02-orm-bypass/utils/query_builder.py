"""
Query Builder - Helper for constructing SQL queries
"""

class QueryBuilder:
    def build_where_clause(self, conditions):
        """Build WHERE clause from conditions dict"""
        if not conditions:
            return "1=1", []

        clauses = []
        params = []

        for column, value in conditions.items():
            clauses.append(f"{column} = ?")
            params.append(value)

        where_clause = " AND ".join(clauses)
        return where_clause, params

    def build_order_clause(self, sort_fields):
        """
        Build ORDER BY clause
        Note: This doesn't make it safe, just constructs the string
        """
        if not sort_fields:
            return ""

        if isinstance(sort_fields, str):
            return f"ORDER BY {sort_fields}"

        return f"ORDER BY {', '.join(sort_fields)}"
