"""
Product Controller - Request handling layer
Extracts parameters and performs basic authentication simulation
"""
from flask import request
from services.product_service import ProductService
from utils.auth_helper import verify_token
from utils.request_logger import log_request


class ProductController:
    def __init__(self):
        self.service = ProductService()

    def search(self, keyword, category, page, page_size):
        """
        Controller: validates request context and delegates to service
        Simulates token-based auth check
        """
        # Simulate token verification (simplified for demo)
        auth_header = request.headers.get('Authorization', 'Bearer demo-token')
        token = auth_header.replace('Bearer ', '') if auth_header else ''
        if not verify_token(token):
            return {'error': 'Unauthorized', 'code': 401}

        # Log the incoming request
        log_request('product_search', {
            'keyword': keyword,
            'category': category,
            'page': page,
        })

        # Basic page/page_size type coercion
        try:
            page_num = int(page)
            size = int(page_size)
        except (ValueError, TypeError):
            page_num = 1
            size = 10

        if page_num < 1:
            page_num = 1
        if size < 1 or size > 100:
            size = 10

        return self.service.search_products(keyword, category, page_num, size)
