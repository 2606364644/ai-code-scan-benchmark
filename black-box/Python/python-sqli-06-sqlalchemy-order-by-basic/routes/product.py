"""
Product Controller - Request handling layer
Extracts parameters, performs basic authentication, applies partial defense
PARTIAL DEFENSE: Escapes single quotes in keyword, but -- and UNION still pass through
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
        PARTIAL DEFENSE: single-quote escaping applied here, but insufficient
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

        # PARTIAL DEFENSE: escape single quotes only - insufficient protection
        # Attackers can still use -- comments and UNION to bypass
        keyword = keyword.replace("'", "''")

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
