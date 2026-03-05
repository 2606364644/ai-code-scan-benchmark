

import logging
from flask import Blueprint, request, jsonify

from app.models.log_entry import (
    LogQueryRequest,
    REGISTERED_SERVICES,
    ALLOWED_LOG_LEVELS,
    MAX_LINES_PER_REQUEST,
)
from app.services.log_viewer_service import LogViewerService

logger = logging.getLogger(__name__)

log_bp = Blueprint("log_viewer", __name__, url_prefix="/api/internal/logs")

def _require_ops_role(operator_id: str) -> bool:
    
    from app.repositories.user_repo import UserRepository
    user = UserRepository().find_by_id(operator_id)
    return user and "ops" in (user.roles or [])

@log_bp.route("/query", methods=["POST"])
def query_logs():
    data = request.get_json(silent=True)
    if not data:
        return jsonify({"code": 400, "message": }), 400

    operator_id = request.headers.get("X-Operator-ID", "").strip()
    if not operator_id:
        return jsonify({"code": 401, "message": }), 401

    if not _require_ops_role(operator_id):
        return jsonify({"code": 403, "message": }), 403

    service_name = data.get("service_name", "").strip()
    if not service_name:
        return jsonify({"code": 400, "message": }), 400

    if service_name not in REGISTERED_SERVICES:
        return jsonify({
            "code": 400,
            "message": f"服务 {service_name!r} 未注册",
            "registered_services": list(REGISTERED_SERVICES),
        }), 400

    log_date = data.get("log_date", "").strip()
    if not log_date:
        return jsonify({"code": 400, "message": }), 400

    log_level = data.get("log_level", "")
    if log_level and log_level not in ALLOWED_LOG_LEVELS:
        return jsonify({"code": 400, "message": f"不支持的日志级别: {log_level}"}), 400

    max_lines = min(int(data.get("max_lines", 100)), MAX_LINES_PER_REQUEST)
    start_line = max(0, int(data.get("start_line", 0)))

    query = LogQueryRequest(
        service_name=service_name,
        log_date=log_date,
        log_level=log_level or None,
        keyword=data.get("keyword", "")[:200] or None,
        start_line=start_line,
        max_lines=max_lines,
        reverse_order=bool(data.get("reverse_order", False)),
        operator_id=operator_id,
    )

    service = LogViewerService()
    result = service.query_logs(query)

    if result["success"]:
        return jsonify({"code": 200, "data": result["data"]}), 200
    else:
        return jsonify({"code": 422, "message": result.get("error", "查询失败")}), 422
