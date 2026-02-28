"""
Product Controller - Request handler
PARTIAL DEFENSE: Validates some inputs but not comprehensively
"""
from services.product import ProductService
from utils.input_validator import InputValidator

class ProductController:
    def __init__(self):
        self.service = ProductService()
        self.validator = InputValidator()

    def get_product_list(self, category, limit, offset, sort_by):
        """
        PARTIAL DEFENSE: Validates pagination parameters
        But validation is insufficient
        """
        # Validate limit and offset are numeric
        validation_result = self.validator.validate_pagination(limit, offset)
        if not validation_result['valid']:
            return {'error': validation_result['message']}

        # Validate category (basic check)
        if category and not self.validator.is_safe_string(category):
            return {'error': 'Invalid category parameter'}

        # Forward to service
        products = self.service.fetch_products(category, limit, offset, sort_by)

        return {
            'status': 'success',
            'data': products,
            'limit': limit,
            'offset': offset
        }
