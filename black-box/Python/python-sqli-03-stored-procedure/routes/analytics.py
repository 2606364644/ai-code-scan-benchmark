"""
Analytics Controller - Request handler
PROPAGATION: Passes user input to service layer with minimal validation
"""
from services.analytics import AnalyticsService
from utils.logger import Logger

class AnalyticsController:
    def __init__(self):
        self.service = AnalyticsService()
        self.logger = Logger()

    def execute_stored_procedure(self, operation, target, condition):
        """
        PROPAGATION: Emulates stored procedure call
        Passes operation name and parameters to service
        """
        self.logger.log(f"Executing procedure: {operation} on {target}")

        # Minimal validation - only checks if strings are provided
        if not all(isinstance(x, str) for x in [operation, target, condition]):
            return {'error': 'All parameters must be strings'}

        results = self.service.run_procedure(operation, target, condition)

        return {
            'status': 'success',
            'operation': operation,
            'results': results
        }
