
class QueryGenerator:
    def build_procedure_sql(self, operation, target, condition):

        if operation.startswith('get'):
            sql = f"SELECT * FROM {target} WHERE {condition}"
        elif operation.startswith('count'):
            sql = f"SELECT COUNT(*) as count FROM {target} WHERE {condition}"
        elif operation.startswith('delete'):
            sql = f"DELETE FROM {target} WHERE {condition}"
        else:

            sql = f"SELECT * FROM {target} WHERE {condition}"

        return sql
