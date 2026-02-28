"""
Query Generator - Utility for constructing dynamic SQL
PROPAGATION: Builds SQL statements from user input
"""

class QueryGenerator:
    def build_procedure_sql(self, operation, target, condition):
        """
        PROPAGATION: Constructs SQL based on operation type
        All parameters are user controlled
        """
        # Build SQL based on operation
        if operation.startswith('get'):
            sql = f"SELECT * FROM {target} WHERE {condition}"
        elif operation.startswith('count'):
            sql = f"SELECT COUNT(*) as count FROM {target} WHERE {condition}"
        elif operation.startswith('delete'):
            sql = f"DELETE FROM {target} WHERE {condition}"
        else:
            # Fallback - still uses user input
            sql = f"SELECT * FROM {target} WHERE {condition}"

        return sql
