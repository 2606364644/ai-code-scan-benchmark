

import logging
from functools import wraps
from typing import Tuple

from flask import request, jsonify, g

logger = logging.getLogger(__name__)

PAGE_MIN = 1
PAGE_SIZE_MIN = 1
PAGE_SIZE_MAX = 200
PAGE_SIZE_DEFAULT = 20

def parse_pagination(f):
    @wraps(f)
    def decorated(*args, **kwargs):
        data = request.get_json(silent=True) or {}

        raw_page = data.get("page", 1)
        raw_page_size = data.get("page_size", PAGE_SIZE_DEFAULT)

        try:
            page = int(raw_page)
            page_size = int(raw_page_size)
        except (ValueError, TypeError):
            return jsonify({
                "code": 400,
                "message": ,
            }), 400

        if page < PAGE_MIN:
            return jsonify({
                "code": 400,
                "message": f"page 不能小于 {PAGE_MIN}",
            }), 400

        if not (PAGE_SIZE_MIN <= page_size <= PAGE_SIZE_MAX):
            return jsonify({
                "code": 400,
                "message": f"page_size 须在 [{PAGE_SIZE_MIN}, {PAGE_SIZE_MAX}] 范围内",
            }), 400

        g.pagination = {
            "page": page,
            "page_size": page_size,
            "offset": (page - 1) * page_size,
        }

        logger.debug("分页参数: page=%d, page_size=%d", page, page_size)
        return f(*args, **kwargs)
    return decorated

def get_pagination() -> Tuple[int, int]:
    pagination = getattr(g, "pagination", None)
    if pagination is None:
        return PAGE_MIN, PAGE_SIZE_DEFAULT
    return pagination["page"], pagination["page_size"]
