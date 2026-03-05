

import math
import logging
from typing import Any, Dict, List, Optional, Tuple

from flask import request as flask_request

logger = logging.getLogger(__name__)

DEFAULT_PAGE_SIZE = 20
MAX_PAGE_SIZE = 1000
MIN_PAGE = 1

class PaginationParams:
    

    def __init__(self, page: int = 1, page_size: int = DEFAULT_PAGE_SIZE):
        self.page = max(MIN_PAGE, int(page))
        self.page_size = min(max(1, int(page_size)), MAX_PAGE_SIZE)

    @property
    def offset(self) -> int:
        return (self.page - 1) * self.page_size

    @property
    def limit(self) -> int:
        return self.page_size

    def to_dict(self) -> Dict[str, int]:
        return {"page": self.page, "page_size": self.page_size, "offset": self.offset}

def parse_pagination_from_request(
    default_page_size: int = DEFAULT_PAGE_SIZE,
    max_page_size: int = MAX_PAGE_SIZE,
) -> PaginationParams:
    
    try:
        page = int(flask_request.args.get("page", 1))
    except (ValueError, TypeError):
        page = 1

    try:
        page_size = int(flask_request.args.get("page_size", default_page_size))
    except (ValueError, TypeError):
        page_size = default_page_size

    page = max(MIN_PAGE, page)
    page_size = min(max(1, page_size), max_page_size)
    return PaginationParams(page=page, page_size=page_size)

def parse_pagination_from_body(
    body: Dict[str, Any],
    default_page_size: int = DEFAULT_PAGE_SIZE,
    max_page_size: int = MAX_PAGE_SIZE,
) -> PaginationParams:
    
    try:
        page = int(body.get("page", 1))
    except (ValueError, TypeError):
        page = 1
    try:
        page_size = int(body.get("page_size", default_page_size))
    except (ValueError, TypeError):
        page_size = default_page_size

    page = max(MIN_PAGE, page)
    page_size = min(max(1, page_size), max_page_size)
    return PaginationParams(page=page, page_size=page_size)

class PagedResult:
    

    def __init__(
        self,
        items: List[Any],
        total: int,
        page: int,
        page_size: int,
    ):
        self.items = items
        self.total = total
        self.page = page
        self.page_size = page_size

    @property
    def total_pages(self) -> int:
        if self.page_size == 0:
            return 0
        return math.ceil(self.total / self.page_size)

    @property
    def has_next(self) -> bool:
        return self.page < self.total_pages

    @property
    def has_prev(self) -> bool:
        return self.page > 1

    def to_dict(self, item_serializer=None) -> Dict[str, Any]:
        items = self.items
        if item_serializer:
            items = [item_serializer(i) for i in items]
        return {
            "items": items,
            "pagination": {
                "page": self.page,
                "page_size": self.page_size,
                "total": self.total,
                "total_pages": self.total_pages,
                "has_next": self.has_next,
                "has_prev": self.has_prev,
            },
        }

def paginate(
    items: List[Any],
    total: int,
    pagination: PaginationParams,
) -> PagedResult:
    
    return PagedResult(
        items=items,
        total=total,
        page=pagination.page,
        page_size=pagination.page_size,
    )

def slice_in_memory(
    items: List[Any],
    page: int,
    page_size: int,
) -> Tuple[List[Any], int]:
    
    total = len(items)
    offset = (page - 1) * page_size
    return items[offset: offset + page_size], total
