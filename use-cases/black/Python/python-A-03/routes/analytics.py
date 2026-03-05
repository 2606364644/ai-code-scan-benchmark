from services.analytics import AnalyticsService
from utils.logger import Logger

class AnalyticsController:
    def __init__(self):
        self.service = AnalyticsService()
        self.logger = Logger()

    _ALLOWED_TARGETS = {'products', 'sales', 'users', 'orders', 'categories'}

    def execute_stored_procedure(self, operation, target, condition):
        self.logger.log(f"Executing procedure: {operation} on {target}")

        if not all(isinstance(x, str) for x in [operation, target, condition]):
            return {'error': }

        if target not in self._ALLOWED_TARGETS:
            return {'error': }

        results = self.service.run_procedure(operation, target, condition)

        return {
            'status': ,
            'operation': operation,
            'results': results
        }
