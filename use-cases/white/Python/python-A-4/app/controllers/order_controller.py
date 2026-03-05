

import logging
from flask import Blueprint, request, jsonify

from app.models.shard_table import (
    ALLOWED_ORDER_STATUSES,
    ALLOWED_ORDER_SORT_COLUMNS,
    MIN_YEAR,
    MAX_YEAR,
)
from app.services.order_query_service import OrderQueryService

logger = logging.getLogger(__name__)

order_bp = Blueprint("order", __name__, url_prefix="/api/v1/orders")

def _get_service() -> OrderQueryService:
    from app.infrastructure.db import get_db_session
    return OrderQueryService(db_session=get_db_session())

@order_bp.route("/search", methods=["POST"])
def search_orders():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    requester_id = request.headers.get("X-User-ID", "").strip()
    if not requester_id:
        return jsonify({"code": 401, "message": }), 401

    year = data.get("year")
    if year is None:
        return jsonify({"code": 400, "message": }), 400

    try:
        year = int(year)
    except (ValueError, TypeError):
        return jsonify({"code": 400, "message": }), 400

    if not (MIN_YEAR <= year <= MAX_YEAR):
        return jsonify({
            "code": 400,
            "message": f"年份须在 {MIN_YEAR}~{MAX_YEAR} 之间",
        }), 400

    status = data.get("status")
    if status and status not in ALLOWED_ORDER_STATUSES:
        return jsonify({
            "code": 400,
            "message": f"非法订单状态: {status}",
            "allowed": list(ALLOWED_ORDER_STATUSES),
        }), 400

    sort_column = data.get("sort_column", "created_at")
    if sort_column not in ALLOWED_ORDER_SORT_COLUMNS:
        return jsonify({
            "code": 400,
            "message": f"排序列 {sort_column!r} 不在白名单中",
            "allowed": sorted(ALLOWED_ORDER_SORT_COLUMNS),
        }), 400

    sort_order = data.get("sort_order", "DESC").upper()
    if sort_order not in ("ASC", "DESC"):
        return jsonify({"code": 400, "message": }), 400

    service = _get_service()
    result = service.query_orders_by_year(
        requester_id=requester_id,
        year=year,
        user_id=data.get("user_id"),
        status=status,
        start_date=data.get("start_date"),
        end_date=data.get("end_date"),
        min_amount=data.get("min_amount"),
        max_amount=data.get("max_amount"),
        sort_column=sort_column,
        sort_order=sort_order,
        page=max(1, int(data.get("page", 1))),
        page_size=min(200, max(1, int(data.get("page_size", 20)))),
    )

    if result["success"]:
        return jsonify({"code": 200, "data": result}), 200
    else:
        return jsonify({"code": 422, "message": result.get("error", "查询失败")}), 422

@order_bp.route("/cross-year", methods=["POST"])
def cross_year_query():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    requester_id = request.headers.get("X-User-ID", "").strip()
    if not requester_id:
        return jsonify({"code": 401, "message": }), 401

    user_id = data.get("user_id", "").strip()
    if not user_id:
        return jsonify({"code": 400, "message": }), 400

    try:
        year_from = int(data.get("year_from", 0))
        year_to = int(data.get("year_to", 0))
    except (ValueError, TypeError):
        return jsonify({"code": 400, "message": }), 400

    service = _get_service()
    result = service.query_user_orders_across_years(
        requester_id=requester_id,
        user_id=user_id,
        year_from=year_from,
        year_to=year_to,
    )

    if result["success"]:
        return jsonify({"code": 200, "data": result}), 200
    else:
        return jsonify({"code": 422, "message": result.get("error", "查询失败")}), 422
