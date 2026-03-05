import time
from models.product_model import ProductModel

_cache = {}
_CACHE_TTL = 60

class ProductService:
    def __init__(self):
        self.model = ProductModel()

    def search_products(self, keyword, category, page, page_size):
        cache_key = f"search:{keyword}:{category}:{page}:{page_size}"
        cached = _cache.get(cache_key)
        if cached and (time.time() - cached['ts']) < _CACHE_TTL:
            return cached['data']

        offset = (page - 1) * page_size
        products = self.model.search_by_keyword(keyword, category, page_size, offset)

        total = self.model.count_by_keyword(keyword, category)

        formatted = [self._format_product(p) for p in products]

        result = {
            'keyword': keyword,
            'category': category,
            'page': page,
            'page_size': page_size,
            'total': total,
            'results': formatted,
        }

        _cache[cache_key] = {'data': result, 'ts': time.time()}
        return result

    def _format_product(self, product):
        
        return {
            'id': product.get('id'),
            'name': product.get('name'),
            'category': product.get('category'),
            'price': product.get('price'),
            'stock': product.get('stock'),
            'status': product.get('status'),
        }
