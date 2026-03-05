

import logging
from flask import Blueprint, request, jsonify

from app.models.analytics import (
    ALLOWED_DATASETS,
    DATASET_GROUP_BY_COLUMNS,
    DATASET_METRIC_COLUMNS,
    ALLOWED_AGG_FUNCTIONS,
)
from app.services.analytics_service import AnalyticsService

logger = logging.getLogger(__name__)

analytics_bp = Blueprint("analytics", __name__, url_prefix="/api/v1/analytics")

def _get_service() -> AnalyticsService:
    from app.infrastructure.db import get_db_session
    return AnalyticsService(db_session=get_db_session())

@analytics_bp.route("/query", methods=["POST"])
def run_query():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    requester_id = request.headers.get("X-User-ID", "").strip()
    if not requester_id:
        return jsonify({"code": 401, "message": }), 401

    dataset = data.get("dataset", "").strip()
    if dataset not in ALLOWED_DATASETS:
        return jsonify({
            "code": 400,
            "message": f"不支持的数据集: {dataset}",
            "allowed": list(ALLOWED_DATASETS),
        }), 400

    group_by_columns = data.get("group_by_columns", [])
    if not isinstance(group_by_columns, list) or not group_by_columns:
        return jsonify({"code": 400, "message": }), 400

    allowed_group = DATASET_GROUP_BY_COLUMNS.get(dataset, set())
    invalid_cols = [c for c in group_by_columns if c not in allowed_group]
    if invalid_cols:
        return jsonify({
            "code": 400,
            "message": f"非法的 GROUP BY 列: {invalid_cols}",
            "allowed": sorted(allowed_group),
        }), 400

    metrics = data.get("metrics", [])
    if not isinstance(metrics, list) or not metrics:
        return jsonify({"code": 400, "message": }), 400

    allowed_metric_cols = DATASET_METRIC_COLUMNS.get(dataset, set())
    for m in metrics:
        if not isinstance(m, dict):
            return jsonify({"code": 400, "message": }), 400
        col = m.get("column", "")
        agg = m.get("agg", "").upper()
        if col not in allowed_metric_cols:
            return jsonify({
                "code": 400,
                "message": f"指标列 {col!r} 不在允许列表中",
                "allowed": sorted(allowed_metric_cols),
            }), 400
        if agg not in ALLOWED_AGG_FUNCTIONS:
            return jsonify({
                "code": 400,
                "message": f"不支持的聚合函数: {agg}",
                "allowed": list(ALLOWED_AGG_FUNCTIONS),
            }), 400

    start_date = data.get("start_date", "")
    end_date = data.get("end_date", "")
    if not start_date or not end_date:
        return jsonify({"code": 400, "message": }), 400

    limit = min(int(data.get("limit", 1000)), 10000)

    service = _get_service()
    result = service.run_aggregate_query(
        requester_id=requester_id,
        dataset=dataset,
        group_by_columns=group_by_columns,
        metrics=metrics,
        start_date=start_date,
        end_date=end_date,
        filters=data.get("filters", {}),
        limit=limit,
    )

    if result.get("success"):
        return jsonify({"code": 200, "data": result}), 200
    else:
        return jsonify({"code": 422, "message": result.get("error", "查询失败")}), 422
