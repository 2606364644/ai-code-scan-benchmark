
class PaginationHelper:
    def __init__(self):
        self.default_page_size = 20
        self.max_page_size = 100

    def calculate_offset(self, page_number, page_size):
        if page_number < 1:
            page_number = 1

        return (page_number - 1) * page_size

    def normalize_page_size(self, requested_size):
        try:
            size = int(requested_size)

            if size <= 0:
                return self.default_page_size

            if size > self.max_page_size:
                return self.max_page_size

            return size
        except (ValueError, TypeError):
            return self.default_page_size

    def build_pagination_info(self, total_count, page_number, page_size):
        total_pages = (total_count + page_size - 1) // page_size

        return {
            'total_count': total_count,
            'page': page_number,
            'page_size': page_size,
            'total_pages': total_pages,
            'has_next': page_number < total_pages,
            'has_prev': page_number > 1
        }

    def get_limit_offset_string(self, limit, offset):

        return f"LIMIT {limit} OFFSET {offset}"
