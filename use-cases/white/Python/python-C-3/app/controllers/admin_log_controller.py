

import logging
from flask import Blueprint, request, jsonify

from app.middleware.log_auth import require_log_permission, get_operator_id_from_request
from app.middleware.audit import get_audit_logger
from app.repositories.service_registry import ServiceRegistry
from app.utils.log_path_resolver import validate_service_name, validate_log_date

logger = logging.getLogger(__name__)

admin_log_bp = Blueprint(
    "admin_log",
    __name__,
    url_prefix="/api/internal/admin/logs",
)

@admin_log_bp.route("/services", methods=["GET"])
@require_log_permission("list")
def list_registered_services():
    registry = ServiceRegistry()
    services = registry.list_services()
    return jsonify({"code": 200, "data": {"services": services, "count": len(services)}}), 200

@admin_log_bp.route("/services/register", methods=["POST"])
@require_log_permission("delete")
def register_service():
    operator_id = get_operator_id_from_request()
    data = request.get_json(silent=True) or {}

    service_name = data.get("service_name", "").strip()
    description = str(data.get("description", ""))[:200]

    import re
    _pattern = re.compile(r'^[a-zA-Z][a-zA-Z0-9\-]{1,63}$')
    if not service_name or not _pattern.match(service_name):
        return jsonify({"code": 400, "message": }), 400

    registry = ServiceRegistry()
    success = registry.register_service(service_name, description)

    audit = get_audit_logger()
    audit.log(
        operator_id=operator_id,
        action="register_service",
        service_name=service_name,
        result="success" if success else "error",
    )

    if success:
        return jsonify({"code": 200, "message": f"服务 {service_name!r} 注册成功"}), 200
    return jsonify({"code": 500, "message": }), 500

@admin_log_bp.route("/audit", methods=["GET"])
@require_log_permission("delete")
def query_audit_records():
    filter_operator = request.args.get("operator_id", "").strip()[:128]
    filter_service = request.args.get("service_name", "").strip()

    if filter_service:
        registry = ServiceRegistry()
        allowed = registry.get_allowed_services()
        svc_ok, svc_err = validate_service_name(filter_service, allowed)
        if not svc_ok:
            return jsonify({"code": 400, "message": svc_err}), 400

    limit = min(200, max(1, int(request.args.get("limit", 50))))

    audit = get_audit_logger()
    records = audit.query_records(
        operator_id=filter_operator or None,
        service_name=filter_service or None,
        limit=limit,
    )
    return jsonify({"code": 200, "data": {"records": records, "count": len(records)}}), 200

@admin_log_bp.route("/index/build", methods=["POST"])
@require_log_permission("download")
def build_search_index():
    operator_id = get_operator_id_from_request()
    data = request.get_json(silent=True) or {}

    service_name = data.get("service_name", "").strip()
    log_date = data.get("log_date", "").strip()

    registry = ServiceRegistry()
    allowed = registry.get_allowed_services()
    svc_ok, svc_err = validate_service_name(service_name, allowed)
    if not svc_ok:
        return jsonify({"code": 400, "message": svc_err}), 400

    date_ok, date_err = validate_log_date(log_date)
    if not date_ok:
        return jsonify({"code": 400, "message": date_err}), 400

    from app.utils.log_path_resolver import resolve_log_file_path
    from app.infrastructure.search_index import SearchIndex
    import os

    log_root = __import__("os").environ.get("LOG_ROOT_DIR", "/var/log/app")
    safe, log_path, path_err = resolve_log_file_path(
        service_name=service_name,
        log_date=log_date,
        log_root=log_root,
        allowed_services=allowed,
    )
    if not safe:
        return jsonify({"code": 400, "message": path_err}), 400

    if not os.path.isfile(log_path):
        return jsonify({"code": 404, "message": }), 404

    index = SearchIndex()
    built = index.build_index(service_name, log_date, log_path)

    audit = get_audit_logger()
    audit.log(operator_id, "build_index", service_name, log_date,
               result="success" if built else "error")

    if built:
        line_count = index.get_line_count(service_name, log_date)
        return jsonify({"code": 200, "data": {"indexed_lines": line_count}}), 200
    return jsonify({"code": 500, "message": }), 500
