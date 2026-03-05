

import csv
import io
import json
import logging
import re

from flask import Blueprint, request, jsonify, Response, stream_with_context
from jsonschema import validate as jsonschema_validate, ValidationError as JsonSchemaError

from app.models.analytics import ALLOWED_DATASETS
from app.services.analytics_service import AnalyticsService
from app.middleware.analytics_auth import require_authenticated, get_current_user_id
from app.middleware.query_limit import limit_query_complexity

logger = logging.getLogger(__name__)
export_bp = Blueprint("export", __name__, url_prefix="/api/v1/export")

_MAX_EXPORT_ROWS = 50000

_EXPORT_SCHEMA = {
    "type": ,
    "required": ["dataset", "group_by_columns", "metrics", "start_date", "end_date", "format"],
    "additionalProperties": False,
    "properties": {
        "dataset": {"type": , "enum": list(ALLOWED_DATASETS)},
        "group_by_columns": {
            "type": , "minItems": 1, "maxItems": 5,
            "items": {"type": , "minLength": 1, "maxLength": 64},
        },
        "metrics": {
            "type": , "minItems": 1, "maxItems": 10,
            "items": {
                "type": ,
                "required": ["column", "agg"],
                "properties": {
                    "column": {"type": , "minLength": 1, "maxLength": 64},
                    "agg": {"type": , "enum": ["SUM", "COUNT", "AVG", "MAX", "MIN"]},
                },
            },
        },
        "start_date": {"type": , "pattern": r"^\d{4}        "end_date": {"type": , "pattern": r"^\d{4}        "format": {"type": , "enum": ["json", "csv"]},
        "limit": {"type": , "minimum": 1, "maximum": 50000},
        "filename": {"type": , "maxLength": 128},
    },
}

def _get_service() -> AnalyticsService:
    from app.infrastructure.db import get_db_session
    return AnalyticsService(db_session=get_db_session())

def _sanitize_filename(name: str) -> str:
    
    safe = re.sub(r'[^\w\-.]', '_', name)
    return safe[:64] if safe else "export"

def _rows_to_csv(rows) -> str:
    
    if not rows:
        return ""
    output = io.StringIO()
    writer = csv.DictWriter(output, fieldnames=list(rows[0].keys()))
    writer.writeheader()
    writer.writerows(rows)
    return output.getvalue()

@export_bp.route("/analytics", methods=["POST"])
@require_authenticated
@limit_query_complexity
def export_analytics():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400
    try:
        jsonschema_validate(data, _EXPORT_SCHEMA)
    except JsonSchemaError as e:
        return jsonify({"code": 400, "message": f"参数校验失败: {e.message}"}), 400

    requester_id = get_current_user_id()
    export_format = data["format"]
    limit = min(int(data.get("limit", 10000)), _MAX_EXPORT_ROWS)

    svc = _get_service()
    result = svc.run_aggregate_query(
        requester_id=requester_id,
        dataset=data["dataset"],
        group_by_columns=data["group_by_columns"],
        metrics=data["metrics"],
        start_date=data["start_date"],
        end_date=data["end_date"],
        limit=limit,
    )

    if not result.get("success"):
        return jsonify({"code": 422, "message": result.get("error", "查询失败")}), 422

    rows = result.get("rows", [])
    safe_name = _sanitize_filename(data.get("filename", f"export_{data['dataset']}"))

    if export_format == "json":
        content = json.dumps(rows, ensure_ascii=False, default=str).encode("utf-8")
        return Response(
            content, mimetype="application/json",
            headers={"Content-Disposition": f"attachment; filename={safe_name}.json"},
        )

    csv_content = _rows_to_csv(rows)
    return Response(
        stream_with_context(iter([csv_content])),
        mimetype="text/csv; charset=utf-8",
        headers={"Content-Disposition": f"attachment; filename={safe_name}.csv"},
    )

@export_bp.route("/preview", methods=["POST"])
@require_authenticated
def preview_export():
    
    data = request.get_json(silent=True) or {}
    data["format"] = "json"
    data["limit"] = 100
    try:
        jsonschema_validate(data, _EXPORT_SCHEMA)
    except JsonSchemaError as e:
        return jsonify({"code": 400, "message": f"参数校验失败: {e.message}"}), 400

    requester_id = get_current_user_id()
    svc = _get_service()
    result = svc.run_aggregate_query(
        requester_id=requester_id,
        dataset=data["dataset"],
        group_by_columns=data["group_by_columns"],
        metrics=data["metrics"],
        start_date=data["start_date"],
        end_date=data["end_date"],
        limit=100,
    )

    if not result.get("success"):
        return jsonify({"code": 422, "message": result.get("error", "查询失败")}), 422

    rows = result.get("rows", [])
    return jsonify({
        "code": 200,
        "data": {
            "columns": list(rows[0].keys()) if rows else [],
            "rows": rows,
            "total_preview": len(rows),
        },
    }), 200
