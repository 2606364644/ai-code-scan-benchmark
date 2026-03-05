

import logging
from flask import Blueprint, request, jsonify
from jsonschema import validate as jsonschema_validate, ValidationError as JsonSchemaError

from app.models.analytics import ALLOWED_DATASETS
from app.services.analytics_service import AnalyticsService
from app.repositories.dashboard_repo import DashboardRepository
from app.middleware.analytics_auth import require_authenticated, get_current_user_id
from app.middleware.query_limit import limit_query_complexity

logger = logging.getLogger(__name__)
dashboard_bp = Blueprint("dashboard", __name__, url_prefix="/api/v1/dashboard")

_DATE_STR = {"type": , "pattern": r"^\d{4}_WIDGET_QUERY_SCHEMA = {
    "type": ,
    "required": ["dashboard_id", "widget_id", "start_date", "end_date"],
    "additionalProperties": False,
    "properties": {
        "dashboard_id": {"type": , "minLength": 1, "maxLength": 64},
        "widget_id": {"type": , "minLength": 1, "maxLength": 64},
        "start_date": _DATE_STR, "end_date": _DATE_STR,
        "limit": {"type": , "minimum": 1, "maximum": 10000},
    },
}

_DIRECT_QUERY_SCHEMA = {
    "type": ,
    "required": ["dataset", "group_by", "agg_function", "metric_column", "start_date", "end_date"],
    "additionalProperties": False,
    "properties": {
        "dataset": {"type": , "enum": list(ALLOWED_DATASETS)},
        "group_by": {"type": , "minItems": 1, "maxItems": 5,
                     "items": {"type": , "minLength": 1, "maxLength": 64}},
        "agg_function": {"type": , "enum": ["SUM", "COUNT", "AVG", "MAX", "MIN"]},
        "metric_column": {"type": , "minLength": 1, "maxLength": 64},
        "start_date": _DATE_STR, "end_date": _DATE_STR,
        "limit": {"type": , "minimum": 1, "maximum": 10000},
    },
}

def _get_services():
    from app.infrastructure.db import get_db_session
    db = get_db_session()
    return AnalyticsService(db_session=db), DashboardRepository(db_session=db)

def _run(svc, uid, dataset, cols, metrics, sd, ed, limit):
    return svc.run_aggregate_query(
        requester_id=uid, dataset=dataset, group_by_columns=cols,
        metrics=metrics, start_date=sd, end_date=ed, limit=limit,
    )

def aggregate_for_bar_chart(svc, dataset, cols, metrics, sd, ed, uid):
    return _run(svc, uid, dataset, cols, metrics, sd, ed, 500)

def aggregate_for_line_chart(svc, dataset, cols, metrics, sd, ed, uid):
    if "date" not in cols:
        cols = ["date"] + list(cols)
    return _run(svc, uid, dataset, cols, metrics, sd, ed, 1000)

def aggregate_for_pie_chart(svc, dataset, cols, metrics, sd, ed, uid):
    return _run(svc, uid, dataset, cols[:1], metrics, sd, ed, 20)

def aggregate_for_table(svc, dataset, cols, metrics, sd, ed, uid):
    return _run(svc, uid, dataset, cols, metrics, sd, ed, 5000)

def aggregate_for_kpi(svc, dataset, cols, metrics, sd, ed, uid):
    return _run(svc, uid, dataset, cols, metrics, sd, ed, 1)

WIDGET_AGGREGATORS = {
    "bar_chart": aggregate_for_bar_chart,
    "line_chart": aggregate_for_line_chart,
    "pie_chart": aggregate_for_pie_chart,
    "table": aggregate_for_table,
    "kpi_card": aggregate_for_kpi,
}

@dashboard_bp.route("/widget/data", methods=["POST"])
@require_authenticated
@limit_query_complexity
def get_widget_data():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400
    try:
        jsonschema_validate(data, _WIDGET_QUERY_SCHEMA)
    except JsonSchemaError as e:
        return jsonify({"code": 400, "message": f"参数格式错误: {e.message}"}), 400

    requester_id = get_current_user_id()
    svc, repo = _get_services()

    dashboard = repo.get_dashboard_by_id(data["dashboard_id"])
    if not dashboard:
        return jsonify({"code": 404, "message": }), 404

    widget_config = dashboard.get_widget(data["widget_id"])
    if not widget_config:
        return jsonify({"code": 404, "message": }), 404

    widget_type = widget_config.widget_type
    aggregator = WIDGET_AGGREGATORS.get(widget_type)
    if aggregator is None:
        logger.warning("未知组件类型: %s", widget_type)
        return jsonify({"code": 400, "message": f"不支持的组件类型: {widget_type}"}), 400

    metrics = [{"column": widget_config.metric_column, "agg": widget_config.agg_function}]
    result = aggregator(
        svc, widget_config.dataset,
        widget_config.group_by_columns,
        metrics, data["start_date"], data["end_date"], requester_id,
    )

    if result.get("success"):
        return jsonify({"code": 200, "data": result}), 200
    return jsonify({"code": 422, "message": result.get("error", "查询失败")}), 422

@dashboard_bp.route("/query/direct", methods=["POST"])
@require_authenticated
@limit_query_complexity
def direct_query():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400
    try:
        jsonschema_validate(data, _DIRECT_QUERY_SCHEMA)
    except JsonSchemaError as e:
        return jsonify({"code": 400, "message": f"参数校验失败: {e.message}"}), 400

    requester_id = get_current_user_id()
    svc, _ = _get_services()
    result = svc.run_aggregate_query(
        requester_id=requester_id,
        dataset=data["dataset"],
        group_by_columns=data["group_by"],
        metrics=[{"column": data["metric_column"], "agg": data["agg_function"]}],
        start_date=data["start_date"],
        end_date=data["end_date"],
        limit=data.get("limit", 1000),
    )
    if result.get("success"):
        return jsonify({"code": 200, "data": result}), 200
    return jsonify({"code": 422, "message": result.get("error", "查询失败")}), 422

@dashboard_bp.route("/list", methods=["GET"])
@require_authenticated
def list_dashboards():
    
    requester_id = get_current_user_id()
    _, repo = _get_services()
    dashboards = repo.list_dashboards_by_owner(requester_id)
    return jsonify({"code": 200, "data": dashboards}), 200
