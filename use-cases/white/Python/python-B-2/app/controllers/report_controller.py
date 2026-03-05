

import uuid
import logging
from flask import Blueprint, request, jsonify

from app.models.report import (
    ReportExportTask,
    ReportFilter,
    ALLOWED_EXPORT_FORMATS,
    ALLOWED_REPORT_TYPES,
)
from app.services.report_service import ReportExportService

logger = logging.getLogger(__name__)

report_bp = Blueprint("report", __name__, url_prefix="/api/v1/reports")

def _get_service() -> ReportExportService:
    from app.repositories.report_repo import ReportTaskRepository
    from app.services.report_data_service import ReportDataService
    from app.infrastructure.storage_client import StorageClient
    return ReportExportService(
        task_repository=ReportTaskRepository(),
        data_service=ReportDataService(),
        storage_client=StorageClient(),
    )

@report_bp.route("/export", methods=["POST"])
def export_report():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    requester_id = request.headers.get("X-User-ID", "").strip()
    if not requester_id:
        return jsonify({"code": 401, "message": }), 401

    report_type = data.get("report_type", "").strip()
    if report_type not in ALLOWED_REPORT_TYPES:
        return jsonify({
            "code": 400,
            "message": f"不支持的报表类型: {report_type}",
            "allowed": list(ALLOWED_REPORT_TYPES),
        }), 400

    export_format = data.get("export_format", "pdf").strip()
    if export_format not in ALLOWED_EXPORT_FORMATS:
        return jsonify({
            "code": 400,
            "message": f"不支持的导出格式: {export_format}",
            "allowed": list(ALLOWED_EXPORT_FORMATS),
        }), 400

    filter_data = data.get("filters", {})
    if not isinstance(filter_data, dict):
        return jsonify({"code": 400, "message": }), 400

    start_date = filter_data.get("start_date", "")
    end_date = filter_data.get("end_date", "")
    if not start_date or not end_date:
        return jsonify({"code": 400, "message": }), 400

    report_filter = ReportFilter(
        start_date=start_date,
        end_date=end_date,
        department_ids=filter_data.get("department_ids", []),
        product_ids=filter_data.get("product_ids", []),
        currency=filter_data.get("currency", "CNY"),
        group_by=filter_data.get("group_by", "day"),
        include_deleted=bool(filter_data.get("include_deleted", False)),
        custom_fields=filter_data.get("custom_fields", {}),
    )

    task = ReportExportTask(
        task_id=str(uuid.uuid4()),
        requester_id=requester_id,
        report_type=report_type,
        export_format=export_format,
        filters=report_filter,
    )

    service = _get_service()
    service._task_repo.save(task)
    result = service.execute_task(task.task_id)

    if result["success"]:
        return jsonify({"code": 200, "data": result}), 200
    else:
        return jsonify({"code": 422, "message": result.get("error", "导出失败")}), 422
