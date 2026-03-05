from flask import request
from services.product_service import ProductService
from utils.auth_helper import verify_token
from utils.request_logger import log_request

class ProductController:
    def __init__(self):
        self.service = ProductService()

    def search(self, keyword, category, page, page_size):

        auth_header = request.headers.get('Authorization', 'Bearer demo-token')
        token = auth_header.replace('Bearer ', '') if auth_header else ''
        if not verify_token(token):
            return {'error': , 'code': 401}

        log_request('product_search', {
            'keyword': keyword,
            'category': category,
            'page': page,
        })

        keyword = keyword.replace("'", "''")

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
