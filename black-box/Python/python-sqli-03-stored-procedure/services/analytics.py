"""
Analytics Service - Business logic layer
PROPAGATION: Constructs dynamic SQL and passes to model layer
"""
from models.analytics_model import AnalyticsModel
from utils.query_generator import QueryGenerator

class AnalyticsService:
    def __init__(self):
        self.model = AnalyticsModel()
        self.query_gen = QueryGenerator()

    def run_procedure(self, operation, target, condition):
        """
        PROPAGATION: Constructs SQL based on operation type
        Emulates stored procedure behavior with dynamic SQL
        """
        # Build SQL based on operation and target
        sql_query = self.query_gen.build_procedure_sql(operation, target, condition)

        # Execute as stored procedure
        return self.model.execute_stored_procedure_style(sql_query, operation)
