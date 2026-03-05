

import logging
from flask import Blueprint, request, jsonify

from app.models.data_export import (
    ALLOWED_MODULES,
    ALLOWED_SORT_ORDERS,
    MODULE_SORTABLE_COLUMNS,
)
from app.services.export_service import ExportService

logger = logging.getLogger(__name__)

export_bp = Blueprint("export", __name__, url_prefix="/api/v1/data/export")

def _get_service() -> ExportService:
    from app.infrastructure.db import get_db_session
    from app.repositories.task_repo import ExportTaskRepository
    from app.infrastructure.storage_client import StorageClient
    return ExportService(
        db_session=get_db_session(),
        task_repository=ExportTaskRepository(),
        storage_client=StorageClient(),
    )

@export_bp.route("/", methods=["POST"])
def create_export():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    requester_id = request.headers.get("X-User-ID", "").strip()
    if not requester_id:
        return jsonify({"code": 401, "message": }), 401

    module = data.get("module", "").strip()
    if module not in ALLOWED_MODULES:
        return jsonify({
            "code": 400,
            "message": f"不支持的模块: {module}",
            "allowed": list(ALLOWED_MODULES),
        }), 400

    sort_column = data.get("sort_column", "id").strip()
    allowed_cols = MODULE_SORTABLE_COLUMNS.get(module, set())
    if sort_column not in allowed_cols:
        return jsonify({
            "code": 400,
            "message": f"列 {sort_column!r} 不允许用于排序",
            "allowed_columns": sorted(allowed_cols),
        }), 400

    sort_order = data.get("sort_order", "DESC").upper()
    if sort_order not in ALLOWED_SORT_ORDERS:
        return jsonify({"code": 400, "message": f"非法排序方向: {sort_order}"}), 400

    filter_conditions = data.get("filter_conditions", {})
    if not isinstance(filter_conditions, dict):
        filter_conditions = {}

    page_size = min(int(data.get("page_size", 500)), 1000)
    max_rows = min(int(data.get("max_rows", 10000)), 100000)

    service = _get_service()
    result = service.create_and_execute_export(
        requester_id=requester_id,
        module=module,
        sort_column=sort_column,
        sort_order=sort_order,
        filter_conditions=filter_conditions,
        page_size=page_size,
        max_rows=max_rows,
    )

    if result["success"]:
        return jsonify({"code": 200, "data": result}), 200
    else:
        return jsonify({"code": 422, "message": result.get("error", "导出失败")}), 422
