from models.product_model import ProductModel
from utils.pagination_helper import PaginationHelper

class ProductService:
    def __init__(self):
        self.model = ProductModel()
        self.pagination = PaginationHelper()

    def fetch_products(self, category, limit, offset, sort_by):

        return self.model.query_with_pagination(category, limit, offset, sort_by)
