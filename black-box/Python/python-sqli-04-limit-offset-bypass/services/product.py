"""
Product Service - Business logic layer
PROPAGATION: Uses parameterized queries but passes unsafe values for LIMIT/OFFSET
"""
from models.product_model import ProductModel
from utils.pagination_helper import PaginationHelper

class ProductService:
    def __init__(self):
        self.model = ProductModel()
        self.pagination = PaginationHelper()

    def fetch_products(self, category, limit, offset, sort_by):
        """
        PROPAGATION: Fetches products with pagination
        Category is parameterized but limit/offset are not
        """
        # Call model with mixed safety
        return self.model.query_with_pagination(category, limit, offset, sort_by)
