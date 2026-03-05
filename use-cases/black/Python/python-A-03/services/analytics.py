from models.analytics_model import AnalyticsModel
from utils.query_generator import QueryGenerator

class AnalyticsService:
    def __init__(self):
        self.model = AnalyticsModel()
        self.query_gen = QueryGenerator()

    def run_procedure(self, operation, target, condition):

        sql_query = self.query_gen.build_procedure_sql(operation, target, condition)

        return self.model.execute_stored_procedure_style(sql_query, operation)
