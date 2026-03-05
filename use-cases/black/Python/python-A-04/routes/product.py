from services.product import ProductService
from utils.input_validator import InputValidator

class ProductController:
    def __init__(self):
        self.service = ProductService()
        self.validator = InputValidator()

    def get_product_list(self, category, limit, offset, sort_by):

        validation_result = self.validator.validate_pagination(limit, offset)
        if not validation_result['valid']:
            return {'error': validation_result['message']}

        if category and not self.validator.is_safe_string(category):
            return {'error': }

        products = self.service.fetch_products(category, limit, offset, sort_by)

        return {
            'status': ,
            'data': products,
            'limit': limit,
            'offset': offset
        }
